package sem

import (
	"github.com/sirgwain/stars-asm/dasm/stars/machine"
	"github.com/sirgwain/stars-asm/dasm/typeinfo"
)

// SemBlockProcessor processes semantic effects for one basic block.
type SemBlockProcessor interface {
	ProcessBlock(result *Result, f Func, b Block) (Block, bool)
}

// MachineBlockProcessor processes extracted machine effects for one basic block.
type MachineBlockProcessor interface {
	ProcessMachineBlock(result *Result, f machine.FuncEffects, b machine.BlockEffects) (machine.BlockEffects, bool)
}

// MachineFuncProcessor processes all extracted machine effects for a function.
type MachineFuncProcessor interface {
	ProcessMachineFunc(result *Result, f *machine.FuncEffects) bool
}

// SemFuncProcessor processes a whole semantic function.
type SemFuncProcessor interface {
	ProcessFunc(result *Result, f *Func) bool
}

// PreProcessor describes one named semantic pre-processor pass to modify machine blocks.
type PreProcessor struct {
	Name    string
	Purpose string
	Machine func(*FuncContext) MachineBlockProcessor
	Func    func(*FuncContext) MachineFuncProcessor
}

// Processor describes one named semantic processor pass.
type Processor struct {
	Name    string
	Purpose string
	Func    func(*FuncContext) SemFuncProcessor
	Sem     func(*FuncContext) SemBlockProcessor
}

// PassSnapshot captures the semantic function after one processor pass.
type PassSnapshot struct {
	Index   int
	Name    string
	Func    Func
	Result  *Result
	Effects *machine.FuncEffects
}

// PreProcessorSpecs returns the machine processor pass order.
func PreProcessorSpecs() []PreProcessor {
	return []PreProcessor{
		{
			Name:    "window-context",
			Purpose: "Record the window class of dialog control handles.",
			Func: func(ctx *FuncContext) MachineFuncProcessor {
				return &windowContextProcessor{ctx: ctx}
			},
		},
		{
			Name:    "record-context",
			Purpose: "Record which struct each discriminated buffer view reads in each block.",
			Func: func(ctx *FuncContext) MachineFuncProcessor {
				return &recordContextProcessor{ctx: ctx}
			},
		},
		{
			Name:    "message-context",
			Purpose: "Record the window message a window procedure handles in each block.",
			Func: func(ctx *FuncContext) MachineFuncProcessor {
				return &messageContextProcessor{ctx: ctx}
			},
		},
		{
			Name:    "compiler-helpers",
			Purpose: "Lower pure compiler runtime helpers into structured machine values.",
			Machine: func(*FuncContext) MachineBlockProcessor {
				return &compilerHelpersProcessors{}
			},
		},
		{
			Name:    "normalize-assignment-addresses",
			Purpose: "Recover DGROUP addresses stored into typed near-pointer storage.",
			Machine: func(ctx *FuncContext) MachineBlockProcessor {
				return &normalizeAssignmentAddressesProcessor{ctx: ctx}
			},
		},
		{
			Name:    "normalize-shifts",
			Purpose: "Combine repeated shifts and convert non-bitwise left shifts to multiplications.",
			Machine: func(*FuncContext) MachineBlockProcessor {
				return &normalizeShiftsProcessor{}
			},
		},
		{
			Name:    "normalize-call-args",
			Purpose: "Normalize call arguments while machine word-pair structure is still available.",
			Machine: func(ctx *FuncContext) MachineBlockProcessor {
				return &normalizeCallArgsProcessor{ctx: ctx}
			},
		},
		{
			Name:    "annotate",
			Purpose: "Annotate direct machine local and global storage references.",
			Machine: func(ctx *FuncContext) MachineBlockProcessor {
				return &annotateProcessor{ctx: ctx}
			},
		},
		{
			Name:    "coalesce-copies",
			Purpose: "Coalesce adjacent contiguous machine copy effects into wider copies.",
			Machine: func(*FuncContext) MachineBlockProcessor {
				return &coalesceCopiesProcessor{}
			},
		},
		{
			Name:    "forward-scratch-addresses",
			Purpose: "Forward compiler-spilled address words into the addresses that reload them.",
			Machine: func(ctx *FuncContext) MachineBlockProcessor {
				return &forwardScratchAddressesProcessor{ctx: ctx}
			},
		},
		{
			Name:    "collapse-widevalues",
			Purpose: "Collapse wide values into 32 bit machine types.",
			Func: func(ctx *FuncContext) MachineFuncProcessor {
				return &collapseWideValues{ctx: ctx}
			},
		},
		{
			Name:    "collapse-widestores",
			Purpose: "Collapse adjacent contiguous machine store effects into wider stores.",
			Machine: func(ctx *FuncContext) MachineBlockProcessor {
				return &collapseWideStoresProcessor{ctx: ctx}
			},
		},
		{
			Name:    "collapse-storage-rmw",
			Purpose: "Collapse compiler scratch snapshots followed by split storage read-modify-write sequences.",
			Machine: func(ctx *FuncContext) MachineBlockProcessor {
				return &collapseStorageRMWProcessor{ctx: ctx}
			},
		},
		{
			Name:    "collapse-wide-compares",
			Purpose: "Collapse compiler-lowered multiword comparison ladders into wide predicates.",
			Func: func(ctx *FuncContext) MachineFuncProcessor {
				return &collapseWideComparesProcessor{ctx: ctx}
			},
		},
		// {
		// 	Name:    "symbol-debug",
		// 	Purpose: "Attempt to resolve all symbols after machine pre-processing.",
		// 	Machine: func(ctx *FuncContext) MachineBlockProcessor {
		// 		return &symbolDebugPostMachineProcessor{ctx: ctx}
		// 	},
		// },
	}
}

// ProcessorSpecs returns the semantic processor pass order.
func ProcessorSpecs() []Processor {
	return []Processor{
		// Capture merge operands on their incoming edges before scratch analysis
		// computes reaching definitions and separates overlapping lifetimes.
		{
			Name:    "return-sink",
			Purpose: "Sink top-level return merge arms into predecessor blocks.",
			Func: func(*FuncContext) SemFuncProcessor {
				return &returnSinkProcessor{}
			},
		},
		{
			Name:    "lower-merges",
			Purpose: "Lower semantic merge expressions to typed temporaries on incoming CFG edges.",
			Func: func(*FuncContext) SemFuncProcessor {
				return &lowerMergesProcessor{}
			},
		},
		{
			Name:    "recover-scratch-storage",
			Purpose: "Recover scratch values and addressable objects across the function CFG.",
			Func:    func(*FuncContext) SemFuncProcessor { return &scratchRecoveryProcessor{} },
		},
		{
			Name:    "collapse-wide-arithmetic",
			Purpose: "Reconstruct carry-aware wide arithmetic exposed by scratch recovery.",
			Sem:     func(*FuncContext) SemBlockProcessor { return &collapseWideArithmeticProcessor{} },
		},
		{
			Name:    "union-context",
			Purpose: "Resolve union context for dependent enums.",
			Func: func(ctx *FuncContext) SemFuncProcessor {
				return &unionContextProcessor{ctx: ctx}
			},
		},
		{
			Name:    "resolve-late-addresses",
			Purpose: "Project typed addresses exposed by semantic scratch substitution.",
			Func: func(ctx *FuncContext) SemFuncProcessor {
				return &resolveLateAddressesProcessor{ctx: ctx}
			},
		},
		{
			Name:    "resolve-late-fields",
			Purpose: "Resolve ordinary declared fields hidden inside over-wide semantic accesses.",
			Sem: func(ctx *FuncContext) SemBlockProcessor {
				return &resolveLateFieldsProcessor{ctx: ctx}
			},
		},
		{
			Name:    "recover-captured-bitfields",
			Purpose: "Recover masked field updates captured before a clear-and-insert sequence.",
			Func:    func(*FuncContext) SemFuncProcessor { return &capturedBitfieldsProcessor{} },
		},
		{
			Name:    "resolve-late-bitfields",
			Purpose: "Resolve declared bitfields exposed by semantic scratch-slot substitution.",
			Sem: func(ctx *FuncContext) SemBlockProcessor {
				return &resolveLateBitfieldsProcessor{ctx: ctx}
			},
		},
		{
			Name:    "resolve-enums",
			Purpose: "Resolve enum-typed constants and constrained call result types.",
			Sem: func(ctx *FuncContext) SemBlockProcessor {
				return &resolveEnumsProcessor{ctx: ctx}
			},
		},
		{
			Name:    "dialog-controls",
			Purpose: "Name control ids by the control enum of the dialog they belong to.",
			Sem: func(ctx *FuncContext) SemBlockProcessor {
				return &dialogControlsProcessor{ctx: ctx}
			},
		},
		{
			Name:    "coalesce-word-copies",
			Purpose: "Join adjacent low/high word copies of one 32-bit value into one assignment.",
			Sem: func(*FuncContext) SemBlockProcessor {
				return &coalesceWordCopiesProcessor{}
			},
		},
		{
			Name:    "coalesce-wide-temps",
			Purpose: "Coalesce merge temps that hold low/high parts of the same wide value.",
			Func: func(ctx *FuncContext) SemFuncProcessor {
				return &coalesceWideTempsProcessor{ctx: ctx}
			},
		},
		{
			Name:    "resolve-wide-temp-addresses",
			Purpose: "Project typed addresses through wide pointer temporaries formed by coalescing.",
			Func: func(ctx *FuncContext) SemFuncProcessor {
				return &resolveLateAddressesProcessor{ctx: ctx}
			},
		},
		{
			Name:    "resolve-wide-temp-fields",
			Purpose: "Recover aggregate fields and copies exposed through wide pointer temporaries.",
			Sem: func(ctx *FuncContext) SemBlockProcessor {
				return &resolveLateBitfieldsProcessor{ctx: ctx}
			},
		},
		{
			Name:    "fold-ternaries",
			Purpose: "Fold two-arm merge diamonds into conditional expressions.",
			Func: func(*FuncContext) SemFuncProcessor {
				return &foldTernariesProcessor{}
			},
		},
		{
			Name:    "materialize-call-results",
			Purpose: "Materialize non-inline call results that remain in later semantic expressions.",
			Func: func(*FuncContext) SemFuncProcessor {
				return &callResultProcessor{}
			},
		},
		{
			Name:    "resolve-const-types",
			Purpose: "Resolve consts to their semantic types.",
			Sem: func(ctx *FuncContext) SemBlockProcessor {
				return &resolveConstTypesProcessor{}
			},
		},
		{
			Name:    "simplify-word-projections",
			Purpose: "Simplify word projections of 16-bit products, 16-bit right shifts and identity masks once wide pairing is done.",
			Sem:     func(*FuncContext) SemBlockProcessor { return &simplifyWordProjectionsProcessor{} },
		},
		{
			Name:    "ctype",
			Purpose: "Rewrite MSC ctype.h table lookups to calls of the matching runtime function.",
			Sem: func(ctx *FuncContext) SemBlockProcessor {
				return &ctypeProcessor{ctx: ctx}
			},
		},
		{
			Name:    "native-heap-header",
			Purpose: "Replace the Win16 heap block header size with sizeof(HB) for the native compile.",
			Func: func(*FuncContext) SemFuncProcessor {
				return &nativeHeapHeaderProcessor{}
			},
		},
		{
			Name:    "native-struct-sizes",
			Purpose: "Replace Win16 struct sizes in byte counts and struct size fields with sizeof for the native compile.",
			Func: func(*FuncContext) SemFuncProcessor {
				return &nativeStructSizesProcessor{}
			},
		},
		{
			Name:    "native-records",
			Purpose: "Keep file records of structs that start with pointers in their Win16 layout for the native compile.",
			Func: func(*FuncContext) SemFuncProcessor {
				return &nativeRecordsProcessor{}
			},
		},
		{
			Name:    "native-points",
			Purpose: "Convert points between Stars' POINT16 and Win32 POINT where they cross the Win32 API.",
			Sem: func(*FuncContext) SemBlockProcessor {
				return &nativePointsProcessor{}
			},
		},
		{
			Name:    "native-edit-sel",
			Purpose: "Repack sent EM_SETSEL selections from Win16's MAKELONG(start, end) lParam into Win32's wParam and lParam.",
			Sem: func(ctx *FuncContext) SemBlockProcessor {
				return &nativeEditSelProcessor{ctx: ctx}
			},
		},
		{
			Name:    "native-frame-class",
			Purpose: "Give the frame window class the Stars icon, which Win16 supplied only while minimized, and the FrameWndProc16 shim that defers restore commands to the message loop.",
			Sem: func(ctx *FuncContext) SemBlockProcessor {
				return &nativeFrameClassProcessor{ctx: ctx}
			},
		},
		{
			Name:    "native-listbox-height",
			Purpose: "Create runtime listboxes with LBS_NOINTEGRALHEIGHT, since Win32 listboxes trim their height on every resize where Win16 ones only did at creation.",
			Sem: func(*FuncContext) SemBlockProcessor {
				return &nativeListboxHeightProcessor{}
			},
		},
		{
			Name:    "native-param-arrays",
			Purpose: "Copy parameters that the code walks through a pointer into a local array, since native stack arguments are not adjacent 16-bit words.",
			Func: func(ctx *FuncContext) SemFuncProcessor {
				return &nativeParamArraysProcessor{ctx: ctx}
			},
		},
		{
			Name:    "native-cybertron",
			Purpose: "Repair Cybertron behavior that depends on the Win16 stack layout: recycle writes for absent designs, whose index -1 corrupted a dead pointer, and the mine-laying order whose unset task union holds what the overlapping block locals left.",
			Func: func(ctx *FuncContext) SemFuncProcessor {
				return &nativeCybertronProcessor{ctx: ctx}
			},
		},
		{
			Name:    "native-macinti",
			Purpose: "Give Macinti's late-game fleet splits the 16-entry array the copied ship design code expects, whose marks the Win16 code stored into neighboring locals.",
			Func: func(ctx *FuncContext) SemFuncProcessor {
				return &nativeMacintiProcessor{ctx: ctx}
			},
		},
		{
			Name:    "native-negative-index",
			Purpose: "Make reads through an index that may be -1 return what the Win16 layout placed before the array, which native layouts place elsewhere.",
			Func: func(ctx *FuncContext) SemFuncProcessor {
				return &nativeNegativeIndexProcessor{ctx: ctx}
			},
		},
		{
			Name:    "native-casts",
			Purpose: "Cast values the original compiler converted implicitly for the native compile, and simplify exact floating promotions.",
			Sem: func(ctx *FuncContext) SemBlockProcessor {
				return &nativeCastsProcessor{ctx: ctx}
			},
		},
		{
			Name:    "simplify-booleans",
			Purpose: "Write boolean ternaries and comparisons of booleans with 0 as the comparisons they are.",
			Sem:     func(*FuncContext) SemBlockProcessor { return &simplifyBooleansProcessor{} },
		},
		{
			Name:    "byte-stores",
			Purpose: "Drop the low-byte projection from values stored into byte storage, which the store truncates the same way.",
			Sem:     func(*FuncContext) SemBlockProcessor { return &byteStoresProcessor{} },
		},
		{
			Name:    "char-arithmetic",
			Purpose: "Write the printable constants of character arithmetic as character literals.",
			Sem:     func(*FuncContext) SemBlockProcessor { return &charArithmeticProcessor{} },
		},
		{
			Name:    "recover-field-copies",
			Purpose: "Recover complete aggregate copies from declared field copies and merge edges.",
			Func:    func(*FuncContext) SemFuncProcessor { return &fieldCopiesProcessor{} },
		},
		{
			Name:    "forward-temps",
			Purpose: "Forward temps that only relay a value to the next effect, and assign copied temps' values to their copy directly.",
			Func: func(ctx *FuncContext) SemFuncProcessor {
				return &forwardTempsProcessor{fs: ctx.fs, writes: ctx.writes.Of}
			},
		},
		{
			Name:    "return-temp-sink",
			Purpose: "Return complete edge definitions directly instead of through a shared temp.",
			Func:    func(ctx *FuncContext) SemFuncProcessor { return &returnTempsProcessor{fs: ctx.fs} },
		},
		{
			Name:    "split-locals",
			Purpose: "Rename a block-scoped local whose writes would replace the value of a same-named local still in use, since lowering declares one variable per name.",
			Func: func(ctx *FuncContext) SemFuncProcessor {
				return &splitLocalsProcessor{fs: ctx.fs}
			},
		},
		{
			// Last before lowering, so no earlier pass sees an expression
			// with a side effect other than a call.
			Name:    "post-increments",
			Purpose: "Fold a temp that saves a local before it steps by one into the temp's use as x++ or x--.",
			Func: func(*FuncContext) SemFuncProcessor {
				return &postIncrementsProcessor{}
			},
		},
		{
			Name:    "remove-empty-blocks",
			Purpose: "Remove unreferenced empty semantic blocks.",
			Func: func(*FuncContext) SemFuncProcessor {
				return &removeEmptyBlocksProcessor{}
			},
		},
	}
}

// ProcessorRunner applies configured lowering processors to a function.
type ProcessorRunner struct {
	ctx            *FuncContext
	fn             *Func
	preSpecs       []PreProcessor
	specs          []Processor
	onPass         func(PassSnapshot) error
	machineEffects *machine.FuncEffects
}

// NewProcessorRunner creates a semantic processor runner.
func NewProcessorRunner(ctx *FuncContext, fn *Func) *ProcessorRunner {
	return &ProcessorRunner{ctx: ctx, fn: fn, preSpecs: PreProcessorSpecs(), specs: ProcessorSpecs()}
}

// WithMachineEffects gives the runner extracted machine effects to process before semantic passes.
func (runner *ProcessorRunner) WithMachineEffects(effects *machine.FuncEffects) *ProcessorRunner {
	runner.machineEffects = effects.Clone()
	return runner
}

// WithPassSnapshots installs a callback invoked after each semantic processor pass.
func (runner *ProcessorRunner) WithPassSnapshots(onPass func(PassSnapshot) error) *ProcessorRunner {
	runner.onPass = onPass
	return runner
}

// PreRun applies machine processors before semantic conversion.
func (runner *ProcessorRunner) PreRun(result *Result) error {
	for i, spec := range runner.preSpecs {
		if spec.Func != nil {
			processor := spec.Func(runner.ctx)
			processor.ProcessMachineFunc(result, runner.machineEffects)
		}
		if spec.Machine != nil {
			processor := spec.Machine(runner.ctx)
			for i := range runner.machineEffects.Blocks {
				runner.ctx.SetCurrentBlock(runner.machineEffects.Blocks[i].Block)

				next, changed := processor.ProcessMachineBlock(result, *runner.machineEffects, runner.machineEffects.Blocks[i])
				if changed {
					runner.machineEffects.Blocks[i] = next
				}
			}
		}

		if runner.onPass != nil {
			if err := runner.onPass(PassSnapshot{
				Index:   i + 1,
				Name:    spec.Name,
				Result:  result,
				Effects: runner.machineEffects,
			}); err != nil {
				return err
			}
		}

	}
	runner.ctx.ClearCurrentBlock()
	return nil
}

// Run applies semantic processors to the runner's function.
func (runner *ProcessorRunner) Run(result *Result) error {
	for i, spec := range runner.specs {

		if spec.Sem != nil {
			processor := spec.Sem(runner.ctx)
			for i := range runner.fn.Blocks {
				runner.ctx.SetCurrentBlock(runner.fn.Blocks[i].ID)
				next, changed := processor.ProcessBlock(result, *runner.fn, runner.fn.Blocks[i])
				if changed {
					runner.fn.Blocks[i] = next
				}
			}
			runner.ctx.ClearCurrentBlock()
		}
		if spec.Func != nil {
			processor := spec.Func(runner.ctx)
			processor.ProcessFunc(result, runner.fn)
		}
		if runner.onPass != nil {
			if err := runner.onPass(PassSnapshot{
				Index:  i + 1 + len(runner.preSpecs),
				Name:   spec.Name,
				Func:   *runner.fn,
				Result: result,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

// Lower processes machine effects and reports each semantic pass result.
func Lower(ctx *FuncContext, effects *machine.FuncEffects, onPass func(PassSnapshot) error) (Func, *Result, error) {
	result := newResult(ctx.fs)
	runner := NewProcessorRunner(ctx, nil).WithMachineEffects(effects).WithPassSnapshots(onPass)

	// preprocess the machine effects
	runner.PreRun(result)

	// convert preprocessed machine effects to sem effects
	runner.fn = convertMachineToFunc(ctx, result, runner.machineEffects)
	if err := runner.Run(result); err != nil {
		return Func{}, nil, err
	}

	return *runner.fn, result, nil
}

// newResult creates an empty semantic lowering and back-annotation result.
func newResult(function *typeinfo.Function) *Result {
	return &Result{
		Operands: make(map[machine.AnnotationKey]Annotation),
		Memory:   make(map[string][]Annotation),
		Values:   make(map[string]Annotation),
		function: function,
	}
}

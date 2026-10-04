package stars

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/sirgwain/stars-asm/dasm/stars/machine"
	"github.com/sirgwain/stars-asm/dasm/stars/symresolve"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sirgwain/stars-asm/dasm/stars/asm"
	"github.com/sirgwain/stars-asm/dasm/stars/ir"
	"github.com/sirgwain/stars-asm/dasm/stars/resources"
	"github.com/sirgwain/stars-asm/dasm/stars/sem"
	"github.com/sirgwain/stars-asm/dasm/stars/templates"
	"github.com/sirgwain/stars-asm/dasm/typeinfo"
)

type DumpAllResult struct {
	OutDir    string
	Analysis  DumpAllAnalysis            `json:"analysis,omitempty"`
	Functions map[string]DumpAllAnalysis `json:"functions,omitempty"`
}

type DumpAllAnalysis struct {
	sem.AnalyzeResult
	IR ir.AnalyzeResult `json:"ir,omitzero"`
}

type UnionFacts struct {
	FunctionPathFacts []typeinfo.FunctionPathFactJSON `json:"function_path_facts"`
	BlockMemberFacts  []typeinfo.BlockMemberFactJSON  `json:"block_member_facts,omitempty"`
}

func DumpAll(img *asm.ImageNE, sdb *typeinfo.SymbolDB, opt DumpAllOptions) (DumpAllResult, error) {
	result := DumpAllResult{OutDir: opt.OutDir}

	if strings.TrimSpace(opt.OutDir) == "" {
		return DumpAllResult{}, fmt.Errorf("no output dir defined")
	}

	// make the base output dir
	if err := os.MkdirAll(opt.OutDir, 0o755); err != nil {
		return result, fmt.Errorf("mkdir %s: %w", opt.OutDir, err)
	}

	funcs := make([]*typeinfo.Function, 0, len(sdb.Functions))
	for _, f := range sdb.Functions {
		if f.IsOverride() {
			continue
		}
		funcs = append(funcs, f)
	}
	slices.SortFunc(funcs, func(a, b *typeinfo.Function) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})

	labels := make(map[string][]labelExport, len(funcs))
	switches := make(map[string][]switchExport, len(funcs))
	exportResolver := symresolve.NewResolver(img, sdb)
	functionLines := make(map[string]functionLinesExport, len(funcs))
	linesOutDir := filepath.Join(opt.OutDir, "lines")
	if err := os.MkdirAll(linesOutDir, 0o755); err != nil {
		return result, fmt.Errorf("mkdir %s: %w", linesOutDir, err)
	}
	result.Functions = make(map[string]DumpAllAnalysis, len(funcs))
	funcAnalyses := make(map[string]FuncAnalysis, len(funcs))
	funcCBodies := make(map[string]string, len(funcs))
	funcPathFacts := UnionFacts{
		FunctionPathFacts: make([]typeinfo.FunctionPathFactJSON, 0, len(funcs)),
	}

	if opt.EmitStructs {
		structsPath := filepath.Join(opt.OutDir, "structs.h")
		structs, err := orderedDumpStructs(sdb)
		if err != nil {
			return DumpAllResult{}, err
		}

		f, err := os.Create(structsPath)
		if err != nil {
			return DumpAllResult{}, err
		}

		slog.Debug("Dumping structs.h", "path", structsPath, "count", len(structs))
		if err := templates.RenderDumpStructs(f, templates.NewDumpStructsView(structs, templates.DumpOptions{})); err != nil {
			f.Close()
			return DumpAllResult{}, err
		}
		if err := f.Close(); err != nil {
			return result, fmt.Errorf("close %s: %w", structsPath, err)
		}
	}

	// output globals, common, headers
	if opt.EmitC {
		// common.h
		commonPath := filepath.Join(opt.OutDir, "common.h")

		f, err := os.Create(commonPath)
		if err != nil {
			return DumpAllResult{}, err
		}

		slog.Debug("Dumping common.h", "path", commonPath)
		if err := templates.RenderCommon(f, templates.DumpCommonView{Modules: sdb.Modules}); err != nil {
			f.Close()
			return DumpAllResult{}, err
		}
		if err := f.Close(); err != nil {
			return result, fmt.Errorf("close %s: %w", commonPath, err)
		}

		// win16defines.h
		definesPath := filepath.Join(opt.OutDir, "win16defines.h")
		f, err = os.Create(definesPath)
		if err != nil {
			return DumpAllResult{}, err
		}

		slog.Debug("Dumping win16defines.h", "path", definesPath)
		if err := templates.RenderWin16Defines(f, templates.NewWin16DefinesView(sdb.Enums, sdb.Messages)); err != nil {
			f.Close()
			return DumpAllResult{}, err
		}
		if err := f.Close(); err != nil {
			return result, fmt.Errorf("close %s: %w", definesPath, err)
		}

		// enums.h
		source, err := os.ReadFile("./dasm/input/enums.h")
		if err != nil {
			return DumpAllResult{}, err
		}
		enumsPath := filepath.Join(opt.OutDir, "enums.h")
		f, err = os.Create(enumsPath)
		if err != nil {
			return DumpAllResult{}, err
		}
		if err := templates.RenderEnums(f, string(source), sdb.Enums); err != nil {
			f.Close()
			return DumpAllResult{}, err
		}
		if err := f.Close(); err != nil {
			return result, fmt.Errorf("close %s: %w", enumsPath, err)
		}

		// res/: resource script, resource.h and the files the script includes
		resDir := filepath.Join(opt.OutDir, "res")
		slog.Debug("Dumping resources", "path", resDir)
		if err := resources.Write(resDir, img, sdb); err != nil {
			return DumpAllResult{}, fmt.Errorf("write resources: %w", err)
		}

		for _, module := range sdb.Modules {
			if module == typeinfo.OverrideModule {
				// don't output our override functions, those are just for better typing
				continue
			}
			// .h file
			path := filepath.Join(opt.OutDir, module+".h")
			globals := sdb.GetGlobalsForModule(module)
			functions := sdb.GetFunctionsForModule(module)
			slog.Debug("Dumping .h", "path", path, "globals", len(globals), "functions", len(functions))

			f, err := os.Create(path)
			if err != nil {
				return DumpAllResult{}, err
			}

			if module == typeinfo.GlobalsModule {
				// sort globals
				slices.SortFunc(globals, func(a, b *typeinfo.GlobalVar) int { return strings.Compare(a.CDecl(), b.CDecl()) })
			}

			if err := templates.RenderDumpHeader(f, templates.NewDumpSourceView(module, globals, functions)); err != nil {
				f.Close()
				return DumpAllResult{}, err
			}
			if err := f.Close(); err != nil {
				return result, fmt.Errorf("close %s: %w", path, err)
			}

			for _, g := range globals {
				si, ok := LoadGlobalInitializer(img, sdb, g)
				if ok {
					g.StaticInitializer = FormatInitializerC(sdb, si)
				}
			}

			if module == typeinfo.GlobalsModule {
				path = filepath.Join(opt.OutDir, module+".c")

				f, err = os.Create(path)
				if err != nil {
					return DumpAllResult{}, err
				}

				slog.Debug("Dumping globals .c", "path", path, "globals", len(globals))
				if err := templates.RenderDumpSource(f, templates.NewDumpSourceView(module, globals, nil)); err != nil {
					f.Close()
					return DumpAllResult{}, err
				}
				if err := f.Close(); err != nil {
					return result, fmt.Errorf("close %s: %w", path, err)
				}
			}
		}
	}

	asmOutDir := filepath.Join(opt.OutDir, "asm")
	if opt.EmitASM {
		if err := os.MkdirAll(asmOutDir, 0o755); err != nil {
			return result, fmt.Errorf("mkdir %s: %w", asmOutDir, err)
		}
	}

	effectsOutDir := filepath.Join(opt.OutDir, "effects")
	if opt.EmitEffects {
		if err := os.MkdirAll(effectsOutDir, 0o755); err != nil {
			return result, fmt.Errorf("mkdir %s: %w", effectsOutDir, err)
		}
	}

	semOutDir := filepath.Join(opt.OutDir, "sem")
	if opt.EmitSem {
		if err := os.MkdirAll(semOutDir, 0o755); err != nil {
			return result, fmt.Errorf("mkdir %s: %w", semOutDir, err)
		}
	}

	irOutDir := filepath.Join(opt.OutDir, "ir")
	if opt.EmitIR {
		if err := os.MkdirAll(irOutDir, 0o755); err != nil {
			return result, fmt.Errorf("mkdir %s: %w", irOutDir, err)
		}
	}

	emitFuncDumps := opt.EmitASM || opt.EmitEffects || opt.EmitSem || opt.EmitC || opt.EmitIR
	if emitFuncDumps {
		slog.Debug("Dumping all functions", "count", len(funcs), "outDir", opt.OutDir)
	}

	writes := machine.NewWriteSummaries(img, sdb, symresolve.NewResolver(img, sdb))
	for _, function := range funcs {
		tags := functionSourceTags(sdb, function)
		var analysis FuncAnalysis
		var decoded *asm.DecodedFunc
		var err error
		if emitFuncDumps {
			analysis, err = analyzeFunc(img, sdb, function, templates.DumpOptions{}, writes)
			if err != nil {
				return result, fmt.Errorf("analyze %s: %w", function.Name, err)
			}
			decoded = analysis.Decoded
		} else {
			decoded, err = asm.DecodeFunc(asm.NewFuncContext(img, function))
			if err != nil {
				return result, fmt.Errorf("decode %s: %w", function.Name, err)
			}
		}

		functionSwitches, err := exportSwitches(sdb, exportResolver, function, decoded, tags)
		if err != nil {
			return result, err
		}
		switches[function.Name] = functionSwitches
		functionLabels, err := exportLabels(function, decoded, tags, functionSwitches)
		if err != nil {
			return result, err
		}
		labels[function.Name] = functionLabels
		summary, lines := exportFunctionLines(function, decoded, tags)
		functionLines[function.Name] = summary
		if err := writeSourceJSON(filepath.Join(linesOutDir, function.Name+".json"), lines); err != nil {
			return result, err
		}
		if !emitFuncDumps {
			continue
		}
		funcAnalyses[function.Name] = analysis
		result.Analysis.Merges += analysis.SemAnalysis.Merges
		result.Analysis.Temps += analysis.SemAnalysis.Temps
		result.Analysis.FarPointers += analysis.SemAnalysis.FarPointers
		result.Analysis.HiWords += analysis.SemAnalysis.HiWords
		result.Analysis.LoWords += analysis.SemAnalysis.LoWords
		result.Analysis.BranchHiWords += analysis.SemAnalysis.BranchHiWords
		result.Analysis.BranchLoWords += analysis.SemAnalysis.BranchLoWords
		result.Analysis.SegRegRefs += analysis.SemAnalysis.SegRegRefs
		result.Analysis.IR.Untranslated += analysis.IRAnalysis.Untranslated
		result.Analysis.IR.NumStatements += analysis.IRAnalysis.NumStatements
		result.Analysis.IR.UntranslatedAssign += analysis.IRAnalysis.UntranslatedAssign
		result.Analysis.IR.UntranslatedBitwise += analysis.IRAnalysis.UntranslatedBitwise
		result.Analysis.IR.UntranslatedBranch += analysis.IRAnalysis.UntranslatedBranch
		result.Analysis.IR.UntranslatedPart += analysis.IRAnalysis.UntranslatedPart
		result.Analysis.IR.UntranslatedScratch += analysis.IRAnalysis.UntranslatedScratch
		if len(analysis.IRAnalysis.UntranslatedFailures) != 0 {
			if result.Analysis.IR.UntranslatedFailures == nil {
				result.Analysis.IR.UntranslatedFailures = make(map[string]int)
			}
			for failure, count := range analysis.IRAnalysis.UntranslatedFailures {
				result.Analysis.IR.UntranslatedFailures[failure] += count
			}
		}

		// collect function path facts into a separate list
		funcPathFacts.FunctionPathFacts = append(funcPathFacts.FunctionPathFacts, analysis.SemAnalysis.FunctionPathFacts...)
		funcPathFacts.BlockMemberFacts = append(funcPathFacts.BlockMemberFacts, analysis.SemAnalysis.BlockMemberFacts...)
		analysis.SemAnalysis.FunctionPathFacts = nil
		analysis.SemAnalysis.BlockMemberFacts = nil

		// collect per function analysis
		result.Functions[function.Name] = DumpAllAnalysis{AnalyzeResult: analysis.SemAnalysis, IR: analysis.IRAnalysis}

		if opt.EmitASM {
			path := filepath.Join(asmOutDir, function.Name+".asm")
			f, err := os.Create(path)
			if err != nil {
				return DumpAllResult{}, err
			}

			slog.Debug("Dumping", "fs", function.Name, "path", path)
			if err := DumpFuncDetail(f, img, function, FuncDetailOptions{CommentStyle: FuncDetailCommentAsm}); err != nil {
				f.Close()
				return DumpAllResult{}, err
			}
			if err := renderFuncAsm(f, function, analysis, templates.DumpAsmOptions{}); err != nil {
				f.Close()
				return result, fmt.Errorf("dump asm %s: %w", function.Name, err)
			}
			if err := f.Close(); err != nil {
				return result, fmt.Errorf("close %s: %w", path, err)
			}
		}

		if opt.EmitEffects {
			path := filepath.Join(effectsOutDir, function.Name+".effect")
			f, err := os.Create(path)
			if err != nil {
				return DumpAllResult{}, err
			}

			slog.Debug("Dumping", "fs", function.Name, "path", path)
			if err := DumpFuncDetail(f, img, function, FuncDetailOptions{}); err != nil {
				f.Close()
				return DumpAllResult{}, err
			}
			if err := renderFuncEffects(f, function, analysis, templates.DumpEffectsOptions{ShowAsm: true}); err != nil {
				f.Close()
				return result, fmt.Errorf("dump effect %s: %w", function.Name, err)
			}
			if err := f.Close(); err != nil {
				return result, fmt.Errorf("close %s: %w", path, err)
			}
		}

		if opt.EmitSem {
			path := filepath.Join(semOutDir, function.Name+".sem")
			f, err := os.Create(path)
			if err != nil {
				return DumpAllResult{}, err
			}

			slog.Debug("Dumping", "fs", function.Name, "path", path)
			if err := DumpFuncDetail(f, img, function, FuncDetailOptions{}); err != nil {
				f.Close()
				return DumpAllResult{}, err
			}
			if err := renderFuncSem(f, function, analysis, templates.DumpSemOptions{}); err != nil {
				f.Close()
				return result, fmt.Errorf("dump sem %s: %w", function.Name, err)
			}
			if err := f.Close(); err != nil {
				return result, fmt.Errorf("close %s: %w", path, err)
			}
		}

		if opt.EmitC {
			// record the structured C body for the module files
			var buf bytes.Buffer
			if err := renderFuncRegion(&buf, analysis, DumpOptions{}); err != nil {
				return result, fmt.Errorf("dump c %s: %w", function.Name, err)
			}
			funcCBodies[function.Name] = buf.String()
		}

		if opt.EmitIR {
			var buf bytes.Buffer
			if err := renderFuncIR(&buf, analysis, templates.DumpIROptions{ShowIR: true}); err != nil {
				return result, fmt.Errorf("dump ir %s: %w", function.Name, err)
			}
			path := filepath.Join(irOutDir, function.Name+".ir.c")
			f, err := os.Create(path)
			if err != nil {
				return DumpAllResult{}, err
			}

			slog.Debug("Dumping", "fs", function.Name, "path", path)
			if _, err := f.Write(buf.Bytes()); err != nil {
				f.Close()
				return result, fmt.Errorf("write %s: %w", path, err)
			}
			if err := f.Close(); err != nil {
				return result, fmt.Errorf("close %s: %w", path, err)
			}
		}
	}

	if err := writeSourceJSON(filepath.Join(opt.OutDir, "labels.json"), labels); err != nil {
		return result, err
	}

	if err := writeSourceJSON(filepath.Join(opt.OutDir, "switches.json"), switches); err != nil {
		return result, err
	}

	if err := writeSourceJSON(filepath.Join(opt.OutDir, "function-lines.json"), functionLines); err != nil {
		return result, err
	}

	// dump analysis
	path := filepath.Join(opt.OutDir, "analysis.json")
	f, err := os.Create(path)
	if err != nil {
		return DumpAllResult{}, err
	}

	slog.Debug("Dumping analysis", "path", path)
	unionsJson := json.NewEncoder(f)
	unionsJson.SetIndent("", "  ")
	if err := unionsJson.Encode(result); err != nil {
		f.Close()
		return DumpAllResult{}, err
	}
	if err := f.Close(); err != nil {
		return result, fmt.Errorf("close %s: %w", path, err)
	}

	path = filepath.Join(opt.OutDir, "unions-blockfacts-generated.json")
	f, err = os.Create(path)
	if err != nil {
		return DumpAllResult{}, err
	}

	slog.Debug("Dumping function path facts", "path", path)
	unionsJson = json.NewEncoder(f)
	unionsJson.SetIndent("", "  ")
	if err := unionsJson.Encode(funcPathFacts); err != nil {
		f.Close()
		return DumpAllResult{}, err
	}
	if err := f.Close(); err != nil {
		return result, fmt.Errorf("close %s: %w", path, err)
	}

	if opt.EmitC {
		for _, module := range sdb.Modules {
			if module == typeinfo.OverrideModule || module == typeinfo.GlobalsModule {
				continue
			}

			path := filepath.Join(opt.OutDir, module+".c")
			globals := sdb.GetGlobalsForModule(module)
			functions := sdb.GetFunctionsForModule(module)
			bodies, err := moduleCBodies(functions, funcCBodies)
			if err != nil {
				return DumpAllResult{}, err
			}

			f, err := os.Create(path)
			if err != nil {
				return DumpAllResult{}, err
			}

			slog.Debug("Dumping .c", "path", path, "globals", len(globals), "functions", len(functions))
			if err := templates.RenderDumpSource(f, templates.NewDumpSourceViewWithBodies(module, globals, functions, bodies)); err != nil {
				f.Close()
				return DumpAllResult{}, err
			}
			if err := f.Close(); err != nil {
				return result, fmt.Errorf("close %s: %w", path, err)
			}
		}
	}

	return result, nil
}

// moduleCBodies returns the rendered C functions for a module source file.
func moduleCBodies(functions []*typeinfo.Function, rendered map[string]string) (map[string]string, error) {
	bodies := make(map[string]string, len(functions))
	for _, function := range functions {
		body, ok := rendered[function.Name]
		if !ok {
			return nil, fmt.Errorf("missing rendered c for %s", function.Name)
		}
		bodies[function.Name] = body
	}
	return bodies, nil
}

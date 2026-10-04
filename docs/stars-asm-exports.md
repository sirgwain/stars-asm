# stars-asm exports for manual source reconstruction

This document lists what the reconstruction work in this repository needs from
stars-asm. The decompiled sources are now edited by hand (see `AGENTS.md` and
`HANDOFF.md`), with the per-function listings in `reference/asm`,
`reference/sem` and `reference/ir` as the evidence for the original structure.
Those listings are text meant for people. These requirements add
machine-readable exports so scripts can check and drive the remaining cleanup
passes:

- **`goto` cleanup** (in progress): restructure `goto L_xxxx`, and restore
  original named-label `goto`s that the decompiler dropped.
- **`switch` case ordering** (next): put `case` arms back in original source
  order.
- **Function ordering** (later): put functions in each `.c` back in original
  order.

The exports are read-only data about the original binary. They don't change
decompiler output, so no `.c` or `.h` snapshots should change.

## Where the data lives today

- **Jump tables:** decoded in `dasm/stars/machine/annotate.go`
  (`jumpTableTargets`), but the `.asm` listing shows only
  `JMP cs:[bx+0x7006]`. The table contents, meaning which case value goes to
  which target, are never printed.
- **Source lines:** come from the NB09 line table (`dasm/nb09`,
  `SrcModuleLine`). The listing only tags addresses that begin a statement
  (`; turn3.c:258`).
- **Labels:** stored in `asm.DecodedFunc.Labels`. Debug-info labels appear in
  the listing header (`;   LCommit: L_1714`) and as label lines.
- **Output:** written to `decompiled/` by `dasm/stars/dump_all.go`. The JSON
  files there now (`analysis.json`, `compile-analysis.json`) only contain
  counts.

## Required outputs

Write each file to `decompiled/` next to the existing listings, from the same
`dump all` run. Use one top-level object keyed by function name, the same
names as the `asm/<Func>.asm` files. For each address, give the segment-local
offset as a 4-digit lowercase hex string, matching the `L_xxxx` label names
(`"7b4e"`), and the source line as `{"file": "turn3.c", "line": 258}`. Use
the source file name as the debug info records it, lowercased the way the
listings print it.

Sort keys deterministically: functions by name, entries by address. Re-runs
must then produce byte-identical files.

### 1. `switches.json` (needed for case ordering; highest priority)

One entry for every multiway branch in a function:

- **Jump tables:** an indirect `JMP cs:[bx+…]` table, together with its bounds
  check (`CMP ax, N` / `JA default`) and any bias (`SUB ax, k`).
- **Compare chains:** an `MSC` sequence of `CMP reg, imm` / `JZ target`
  instructions that all test the same register or stack slot and end in a
  default jump, such as `WndProc` message dispatch.

```json
{
  "SatisfyOrders": [
    {
      "addr": "7b4e",
      "kind": "table",
      "operand": "ax <- [bp-action]",
      "operandVar": "action",
      "bias": 1,
      "default": {"addr": "7b74", "src": {"file": "turn3.c", "line": 520}},
      "cases": [
        {"value": 1, "addr": "7232", "src": {"file": "turn3.c", "line": 333}},
        {"value": 2, "addr": "7232", "src": {"file": "turn3.c", "line": 333}}
      ]
    }
  ]
}
```

Field rules:

- **`kind`:** `"table"` or `"chain"`.
- **`operand` and `operandVar`:** what the dispatch value is loaded from.
  `operandVar` is the debug-info name of a local, param or global when that
  resolves (`"message"`, `"action"`, `"ord.grTask"`). Otherwise omit it, or
  use `null`.
- **`value`:** the case value after undoing any bias, so it equals the C
  `case` constant. Give it as a signed decimal integer.
- **Shared targets:** list every value even when several share a target,
  because they become stacked `case` labels in C.
- **Gaps in a table:** if a table gap jumps to the default target, mark it
  `"default": true` instead of listing it as a normal case.
- **`src`:** the source line of the first tagged instruction at or after the
  target address. If the target is the start of a statement, that is its tag.
  Add `"tagged": false` when the line had to be inferred, meaning the target
  address itself has no tag. See section 4.
- **Chains that are really `if` statements:** a compare chain can just as well
  come from an `if`/`else if` sequence. Report every chain anyway, and add
  `"srcLine"` for the line tag of the first `CMP` when it has one. A chain
  whose compares sit on several different source lines is an `if` chain, not
  a `switch`. Set `"multiLine": true` on those so they can be filtered out.

### 2. `labels.json` (needed for the `goto` work)

For each function, every debug-info label and every compiler `L_xxxx` label
that some instruction jumps to:

```json
{
  "DrawResearchDlg": [
    {
      "name": "PrintYear",
      "debug": true,
      "addr": "13dd",
      "src": {"file": "research.c", "line": 491},
      "refs": [
        {"from": "131f", "kind": "jmp", "src": {"file": "research.c", "line": 475}, "backward": false}
      ]
    },
    {
      "name": "L_144a",
      "debug": false,
      "addr": "144a",
      "src": {"file": "research.c", "line": 497},
      "refs": [ ... ]
    }
  ]
}
```

Field rules:

- **`debug`:** `true` for labels from the NB09 symbols, `false` for synthesized
  `L_xxxx` labels.
- **`refs`:** every branch that targets the label: `JMP`, every conditional
  jump, and jump-table entries (`"kind": "table"`, with `"switch"` set to the
  dispatch address).
- **`from` and `src`:** the address of the branch instruction, and the source
  line of the statement that contains it. That is the nearest line tag at or
  before `from`.
- **`backward`:** `true` when the target address is lower than `from`. A
  backward jump to a debug-info label is the evidence for a `goto` loop in the
  original.
- **Unreferenced labels:** include debug-info labels that nothing jumps to,
  with an empty `refs` list.

### 3. `functions.json` additions (needed for function ordering)

Add these fields to each function, either in the existing
`decompiled/functions.json` or in a new `function-lines.json`:

```json
{
  "DrawResearchDlg": {
    "file": "research.c",
    "addr": "0bd0",
    "segment": 9,
    "firstLine": 155,
    "lastLine": 612,
    "len": 6544
  }
}
```

- **`firstLine` / `lastLine`:** the smallest and largest line number the NB09
  line table attributes to the function's address range. In practice that's
  the opening line and the closing-brace line.
- **`file`:** the source module from the line table, not the `.c` file the
  decompiler wrote the function into. Flag any mismatch with
  `"decompiledFile"`.

### 4. `lines/<Func>.json` (lower priority)

A full address-to-line map for every instruction, not only statement starts.
Untagged instructions inherit the most recent tag. Mark each one with
`"tagged": true` or `false`, so consumers can tell an exact statement start
from an inherited line.

```json
{"insts": [{"addr": "7b4e", "line": 258, "tagged": false}, {"addr": "7b74", "line": 520, "tagged": true}]}
```

This is how a reader works out which `if` an untagged compare at the start of
a chain belongs to. If this turns out to be large, a compact form such as
`[["7b4e", 258, 0], …]` is fine.

## Out of scope

- **No decompiler behavior changes.** No new structuring passes, no changes to
  `.c`/`.h` output, and no new `IR` constructs.
- **No reconstruction.** Don't try to produce `case` labels or `goto`s in C.
  The consumer scripts in this repository do that.

## Acceptance checks

These spot checks come from functions already examined by hand. Each one must
hold in the exports.

1. **`SatisfyOrders`, `switches.json`:**
   - **First table** (dispatched through `JMP cs:[bx+0x7006]`, just before
     `L_7018`): the case targets are at `turn3.c` lines 213, 216, 230, 236,
     245 and 252.
   - **Second table** (`L_7b4e`, bias 1, default `7b74`): the target for
     `iActionSetWaypoint` is `turn3.c:267`, `iActionSetAmount` is 282,
     `iActionLoadDunnage` is 308, the load actions are 333, and the unload
     actions are 451.
2. **`RelationsDlg`, `switches.json`:** a `"chain"` on `message` with values
   `0x110`, `0x14`, `0xf`, `0x19`, `0x111` and `2` mapping to `battle.c` lines
   62, 73, 83, 106, 115 and 147.
3. **`ReportDlg`, `switches.json`:** a chain on `msg` whose targets sorted by
   line give the order `WM_CREATE` (129), `WM_SIZE` (168),
   `WM_GETMINMAXINFO` (204), `WM_ERASEBKGND` (209), the button messages
   (222), `WM_VSCROLL` (271), `WM_HSCROLL` (323), `WM_PAINT` (383),
   `WM_DESTROY` (394), and `WM_COMMAND` (432).
4. **`labels.json`:**
   - **`UpdateResearchStatus`:** `RedoItAll` (`turn2.c:2712`) has a backward
     ref from line 2902, and `CheckForBreakthrough` (2756) has a backward ref
     from line 2856.
   - **`DrawVCReport`:** `LOrIt` (`report.c:854`) has a backward ref from
     line 863.
   - **`DrawResearchDlg`:** `PrintYear` (491) has a forward ref from line 475.
5. **Function lines:** `DrawResearchDlg` reports a `firstLine` of 324 or less
   and a `lastLine` of 608 or more. `DrawComingAttractions` is at 324 and
   `CleanUp` at 608.
6. **Determinism:** running `dump all` twice produces byte-identical JSON.

## Delivery

Follow the stars-asm repository's own `AGENTS.md`:

- **Function comments:** Go-style header comments on every new function.
- **Errors:** return errors, never fail silently.
- **Snapshots:** update and keep any snapshots the change affects.
- **Commits:** none on the user's behalf.

When the exports are produced, copy them into this repository's `reference/`
directory next to `asm/`, `sem/` and `ir/`. They are gitignored here like the
listings.

## Progress and review checkpoints

### Checkpoint 1 — line-data foundation (complete)

- `dump all` emits `function-lines.json` and `lines/<Func>.json` for 846 functions.
- Instruction rows include the source file and distinguish exact tags from inherited lines; instructions before the first tag have `line: null`.
- `DrawResearchDlg` covers research.c lines 253–614.
- Exports copied to `reference/`; all 847 JSON files matched byte-for-byte across two runs.
- Full Go unit suite passed and refreshed snapshots without output changes.

### Checkpoint 2 — switch tables (complete)

- `switches.json` now contains all 55 decoded tables across the 846 exported functions. Functions without tables have empty arrays.
- Table entries preserve repeated targets and mark default gaps. Dispatch values undo signed ADD/SUB bias; resolvable stack operands include their debug variable name.
- Target sources use the first NB09 tag on a decoded instruction at or after the target, with `tagged: false` when inferred.
- Default jump stubs are followed to their destination; `default.rawAddr` preserves the original branch target when it differs from `default.addr`.
- Both raw CMP/JBE/JMP and CMP/JA bounds patterns are supported. Missing bounds, unresolved table words, inconsistent entry counts, and default jump cycles return errors.
- `SatisfyOrders` second table passes: dispatch `7b4e`, bias 1, operand `action`, default `7b74` at line 520 (raw target `701e`); case lines are 333, 451, 333, 451, 333, 333, 308, 282, 267.
- Acceptance-check discrepancy: the first table's physical entries map values 1–9 to lines 245, 252, 230, 236, 213, 213, 248, 241, 241. Line 216 is inside the body beginning at line 213, rather than a distinct table target. The export preserves the actual binary targets rather than substituting the expected list.
- Full Go unit suite passed and refreshed snapshots without changes. `switches.json` was byte-identical across two dump runs and copied to `decompiled/` and `reference/`.
- Compare-chain detection and label-reference exports remain pending for subsequent checkpoints.

### Checkpoint 3 — compare chains (complete)

- `switches.json` now includes 307 equality compare chains alongside the 55 tables, with entries sorted by dispatch address.
- Recognizes direct CMP/JZ (or JE), CMP/JNZ (or JNE) with a fallthrough case, and the MSC JNZ-over-near-JMP encoding. Chains require at least two immediate comparisons of the same register or memory slot; single conditions are excluded.
- Case values are signed decimal integers. Shared case destinations remain separate entries; defaults retain jump-stub evidence through `rawAddr`.
- Direct local, parameter, and global operands resolve to debug names. Computed expressions and accesses whose exact field cannot be resolved keep their raw operand and omit `operandVar`.
- `srcLine` is emitted when the first CMP has an exact line tag (75 chains). `multiLine: true` marks different containing source lines (12 chains), using the nearest tag at or before each comparison.
- `RelationsDlg` passes: operand `message`; values 2, 15, 20, 25, 272, 273 map to battle.c lines 147, 83, 73, 106, 62, 115.
- `ReportDlg` passes: operand `msg`; values 1, 2, 5, 15, 20, 36, 273, 276, 277, 513, 515, 516 map to report.c lines 129, 394, 168, 383, 209, 204, 432, 323, 271, 222, 222, 222. Sorting these targets by line reproduces the requested source order, retaining all stacked button cases.
- Regression tests cover both message dispatches and a real multi-line chain (`DrawScanFleetCount`), as well as all existing table checks.
- Full Go unit suite passed and refreshed snapshots without changes. `switches.json` was byte-identical between a lightweight `--structs` dump and a full `--asm` dump, and copied to `decompiled/` and `reference/`.

### Checkpoint 4 — label references and delivery (complete; ready for review)

- `labels.json` covers 846 functions with 39,690 labels (431 debug labels) and 54,424 references.
- Preserves raw JMP and conditional-jump targets, every physical table entry, and all debug labels, including unreferenced labels with `refs: []`.
- Branches that reach a named debug label through JMP stubs additionally reference that label; `via` preserves the first raw target. Raw stub labels and their own references remain present. There are 795 such resolved references.
- Table refs use `from` for the indirect JMP instruction and `switch` for the dispatch entry address used in `switches.json`. Added `value` to distinguish multiple table entries sharing a destination.
- Target source locations use the first tagged decoded instruction at or after the target; reference sources use the nearest tag at or before the branch. Inferred locations carry `tagged: false`.
- Labels sort by address/name; refs sort by branch address/kind/case value. Backward flags compare the exported target with the originating branch instruction.
- All named-label acceptance checks pass:
  - `UpdateResearchStatus.RedoItAll`: target line 2712, backward conditional reference from line 2902 through stub `8a09`.
  - `UpdateResearchStatus.CheckForBreakthrough`: target line 2756, backward references from line 2856 through stub `89a2`.
  - `DrawVCReport.LOrIt`: target line 854, backward reference from line 863.
  - `DrawResearchDlg.PrintYear`: target line 491, forward reference from line 475.
- Regression tests also verify all four distinct table values targeting `SatisfyOrders.L_7232` and preservation of an unreferenced debug symbol on a fully initialized procedure fixture.
- Consolidated reconstruction export collection into the shared dump path; lightweight and analyzed dumps emit the same evidence.
- Full Go unit suite passed; stars package tests passed again after the dump-path consolidation. Snapshot files have no changes. Repository instruction review and `git diff --check` passed.
- All 849 reconstruction JSON files (three aggregate files plus 846 instruction maps) were byte-identical between `dump all --structs` and `dump all --all` runs. The full dump was generated in a temporary directory; all reconstruction exports were copied to `decompiled/` and `reference/`.

### Final review status

All four requested output types are implemented and delivered. The first-table `SatisfyOrders` expectation differs from the binary, as recorded at checkpoint 2; the remaining listed acceptance checks pass. Exact member names for computed/field operands remain best-effort and are omitted when unresolved. No decompiler behavior changes, native parity repairs, or commits were made.

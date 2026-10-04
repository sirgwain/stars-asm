# Wide compares through a call-result pointer

Status: open, not scheduled.

## Problem

In `FTutorTaskDone` (`decompiled/tutor.c`), a 32-bit compare stays split into
two word compares:

```c
t_call_46b2 = LpflFromId(3);
if ((LOWORD(t_call_46b2->rgwtMin[4]) != 0x17f))
    goto L_46d3;
...
L_46c9:
if ((HIWORD(t_call_46b2->rgwtMin[4]) == 0x0))
```

It should be `if (LpflFromId(3)->rgwtMin[4] == 0x17f)`.

The equality ladder is matched by `collapseWideComparesProcessor.matchEquality`
(`dasm/stars/sem/processor_collapsewidecompares.go`), and
`wideMachineCollapser.pair` rebuilds the dword operand as
`load(dword [callresult(FLEET *)+0x5c])`. It then fails
`validWideCompareOperand`, which types the load through
`symbols.symbolFromValue` or `storageLaneFromMemory`. Both need a symbol path
root, and the resolver has none for a call result: `addressFromValue` returns
`resolvedAddress{baseValue: callresult}` with a nil `base`, so
`storageLaneFromResolvedAddress` gives up.

This is the only remaining unexplained `HIWORD` in branch conditions.

## Potential fix

Let the storage resolver root a lane at a typed call-result pointer:

- When `resolvedAddress.base` is nil and `baseValue` is a
  `*machine.CallResult` whose type is a pointer, build a symbol path for the
  pointed-to object (for example a deref of a call-result root) so
  `storageLaneFromResolvedAddress` and `scalarTypeAtOffset` can walk
  `FLEET.rgwtMin[4]` to its `int32_t` leaf.
- Union selection on that path should use the existing call-result member
  facts (`UnionContext.CallResultMemberFor`) rather than root-name facts.
- Other checks that type storage through the resolver (`wideStorageScalarType`,
  `wideAggregateStorage`, bitfield resolution) would pick this up too, so
  regenerate and review all output for other call-result-based accesses that
  change.

# History Manager Notes

This is a note on how to use `historyManager` without ending up with undo/redo state that has drifted away from the real graph.

The graph has a few mutable structures that all need to agree with each other:

- `nodesMap`
- `cordsMap`
- connector sets like `connectedNodeIds`

In the context of undo/redo careful attention needs to be paid to how these operations work on shared mutable state. 

For example, if you try to save connector state before clearing it:

```ts
const inputRefs = value.connectors.input.connectedNodeIds; // SvelteSet
const outputRefs = value.connectors.output.connectedNodeIds; // SvelteSet
deletedRefs[key] = { input: inputRefs, output: outputRefs };

value.connectors.input.connectedNodeIds.clear();
value.connectors.output.connectedNodeIds.clear();
```

`deletedRefs` is not a snapshot. It is just another reference to the same `SvelteSet` objects.

So when the live sets are cleared, the "saved" sets are also cleared. 

That can leave us in a state where:

- cords still existed in `cordsMap`
- both endpoint nodes are missing the corresponding `connectedNodeIds`

## The Pattern

History commands should capture snapshot data outside `historyManager.execute(...)`.

The snapshot should be inert data, not a live mutable reference.

For plain objects or map values, use `structuredClone(...)`.

For `SvelteSet` / `SvelteMap`, use `$state.snapshot(...)` when capturing, then rebuild the reactive structure during restore.

```ts
const deletedRefs: Record<string, { input: string[]; output: string[] }> = {};

for (const [key, value] of nodesMap) {
	deletedRefs[key] = {
		input: $state.snapshot(value.connectors.input.connectedNodeIds),
		output: $state.snapshot(value.connectors.output.connectedNodeIds)
	};
}

historyManager.execute({
	call: () => {
		for (const [_, value] of nodesMap) {
			value.connectors.input.connectedNodeIds.clear();
			value.connectors.output.connectedNodeIds.clear();
		}
		cordMap.clear();
	},
	undo: () => {
		for (const [key, value] of nodesMap) {
			value.connectors.input.connectedNodeIds = new SvelteSet(deletedRefs[key].input);
			value.connectors.output.connectedNodeIds = new SvelteSet(deletedRefs[key].output);
		}
	}
});
```

The important bit is that the snapshot is plain data:

- arrays from `$state.snapshot(...)`
- cloned plain objects from `structuredClone(...)`

and only the live state gets wrapped back into `new SvelteSet(...)`.

## What To Avoid

- Do not store live `SvelteSet`, `SvelteMap`, `Map`, `Set`, array, or object references if later code is going to mutate them.
- Do not restore the snapshot object itself as live state if a later `redo()` will mutate it.
- Do not mix snapshot creation into `call()` if the command is meant to represent one fixed historical change.

## Practical Rule Of Thumb

- `structuredClone(...)` for plain cord/object snapshots.
- `$state.snapshot(...)` for Svelte reactive collection state.
- `new SvelteSet(...)` only when rebuilding live state from the snapshot.
- If in doubt, validate the graph after every `execute`, `record`, `undo`, and `redo`.

The whole issue came from treating "a reference to the current state" as if it were "a snapshot of the old state".

For `historyManager`, those are not the same thing.

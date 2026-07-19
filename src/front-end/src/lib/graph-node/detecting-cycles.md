# Graph Cycle Detection

In order to verify that the graph is indeed a DAG, I'm using a cycle detection with depth first search:

https://www.geeksforgeeks.org/topological-sorting/?ref=header_outind
https://www.geeksforgeeks.org/detect-cycle-in-directed-graph-using-topological-sort

A graph contains a cycle if it has a back edge. A back edge occurs in two situations:

1. When a node has an edge pointing to itself (a self-loop)
2. When a node has an edge pointing to one of its ancestors in the DFS tree

```
A -----> B -----> C
            |        |
            |        |
            v        v
            D <----- E
            |
            |
            v
            F
```

The gist of the algorithm is this:

- Have two Maps:
  - `visited`: stores every Node we have visited
    - This is used to avoid processing the same node multiple times
  - `recursion_stack`: stores nodes in the current DFS (depth first search) path
    - This is used to detect cycles by tracking which nodes we're currently exploring
    - A node gets added to the stack when we start exploring it
    - A node gets removed from the stack when we finish exploring all its neighbours
- For each node:
  - When we visit a node, we immediately add it to both `visited` and `recursion_stack`
  - If we encounter a neighbour that's in `recursion_stack`, we've found a cycle
    - Example: If exploring A->B->C->A, when we get back to A, it will still be in our stack
  - After exploring all neighbours, remove the node from `recursion_stack`

The recursion stack is necessary to account for cases where a one branch connects to another branch:

```
A → B → C → E
    \  ^   ^
     \ |   |
      D → F
```

This is not a cycle and if we just used visited we'd get false positives.

## Improvements

Everytime a user wants to make a connection, we'd do a graph check to verify the integrity of the DAG.

The above approach probably won't scale well to 100s of nodes with dozens of branches. I suspect the input delay would become noticeable in a browser.

TODO

## Why not use Floyds Cycle Algorithm

That can only detect cycles in a graph that does not have branching.

For example, in this graph Floyd's algorithm would fail to detect the cycle:

    A -----> B -----> C
             |        |
             |        |
             v        v
             D <----- E
             |
             |
             v
             F

The tortoise and hare would go down the A->B->D->F path, missing the cycle B->D->E->C->B.

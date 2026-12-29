# SBA packages and SB Data Center (SB Data Fabric)

SBA v1 uses the existing Data Center. It does not introduce another Data Center,
a separate protocol or a second data provider registration. An installed
component participates when its provider declares a Fabric `data()` capability
and named callable operations, as with existing ScriptBoard components.

## Authoring a data capability

Use stable `data().id` and `data().version` values for operation references
and declare a kind and output schema. For example, share a pure local
calculation between visual presentation and a data operation:

```js
function totalValue(items) {
  return items.reduce((sum, value) => sum + value, 0);
}

export function data() {
  return {
    id: "example-total",
    version: "1.0.0",
    operations: {
      total: {
        kind: "transform",
        outputSchema: "example.total.v1"
      }
    }
  };
}

export function total(input) {
  return { amount: totalValue(input.items) };
}
```

- Native `js`: the authored JavaScript is installed unchanged. A named
  `data()` declaration with a stable ID can also define a data-only component
  without `meta()` or visual `render()`. The existing Fabric default-object
  `data()` and operation method form can also be imported as a pure-data SBA
  component. Pure-data packages are not placed on Home by default.
- Native `bar`: put the declaration and operation exports in the normal
  `<script>` section alongside the native component's default render object.
- `model-js`: use the same named data/operation exports in the provider, and
  implement `model(env)` in that module. The package's IR generates the normal
  BAR default render, preserving the provider's named exports. Do not define
  a competing default render object. For instance, `model(env)` could return
  `{amount: totalValue([10, 20])}`; any configured window can project
  `amount` while `total({items:[10,20]})` returns the same value through
  Data Center.

Discovery and invocation use the existing catalog and operations. The
ordinary operation reference in this example is `example-total.total.v1`.
A visual-only provider does not appear as a Data Center component merely
because it was packaged as SBA. The authored Rhythm example has no
`data()` declaration at present and does not publish its statistics to
Data Center.

## Data separation

A table package is a local template, not a published data provider; installation
preserves local compatible table data and metric bindings. The Data Center
does not automatically register table rows as operations. Existing ScriptBoard
table metric bindings remain local table/card functionality.

Data operations run in the existing Fabric execution environment, not the
live visual component instance. Pure local functions can share calculation
logic and schemas, but a Fabric invocation is not a promise of a shared JS
heap, existing visual snapshot, or direct access to component-local
SQLite/KV data. Declaring an operation does not implicitly export live storage,
personal rows or any other component state. Source operations retain their
existing Fabric behavior; the pure-transform example makes no upstream request.

// This pure helper is shared CODE, not a shared VM or a cross-component database.
function readout(items) {
  return { amount: items.reduce((sum, value) => sum + value, 0) };
}
function model() { return readout([10, 20]); }

export function data() {
  return {
    id: "readout-example", version: "1.0.0",
    operations: { total: { kind: "transform", outputSchema: "readout.total.v1" } }
  };
}
export function total(input) { return readout(input.items || []); }

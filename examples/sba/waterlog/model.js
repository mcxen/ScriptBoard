// A normal author supplies the component's data once here; a window never runs
// it independently. These deterministic numbers are deliberately offline.
function model(env) {
  const cupMl = Number((env.inputs || {}).cupMl || 250);
  const cups = 3;
  return { cups, cupMl, amount: cups * cupMl, goal: 1000 };
}

export default {
  render(env) {
    const goal = 8;
    const count = Number(localStorage.getItem("count") || 0);
    const update = delta => () => {
      localStorage.setItem("count", String(Math.max(0, count + delta)));
    };
    const metric = count + " / " + goal;
    const hint = count >= goal ? "目标已达成" : "距离目标还有 " + (goal - count) + " 次";
    const progress = () => h("Progress", {value: count, max: goal, height: 8, color: "#168579"});
    const add = () => h("Button", {key: "add", onClick: update(1)}, "记录一次");

    return {
      title: "专注计数", big: metric, sub: hint,
      card: h("Adaptive", {},
        h("Summary", {title: "专注", big: metric}),
        h("Column", {atWidth: 260, atHeight: 136, padding: 16, gap: 8},
          h("Text", {fontSize: 13}, "专注进度"),
          h("Text", {fontSize: 28, fontWeight: 700}, metric),
          progress(),
          h("Text", {fontSize: 13}, hint))),
      panel: h("Column", {padding: 16, gap: 12},
        h("Text", {fontSize: 20, fontWeight: 600}, "专注 · " + metric),
        progress(), add()),
      detail: h("Column", {padding: 20, gap: 16},
        h("Text", {fontSize: 16}, "累计专注"),
        h("Text", {fontSize: 38, fontWeight: 700}, count + " 次"),
        progress(),
        h("Text", {}, hint),
        h("Row", {gap: 10}, add(),
          h("Button", {key: "undo", onClick: update(-1)}, "撤销一次")))
    };
  }
};

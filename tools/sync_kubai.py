"""Regenerate ScriptBoard's offline Kubai catalog and toolkit-independent motion code."""

import json
import re
import subprocess
from pathlib import Path

MODULE = "github.com/kubai087/kubai-icons/packages/mygo@v0.28.1"
CHECKSUM = "h1:fgPxRwEsHEG0htUNiOnS1E8AnJKmhyhHcd7h57vGuj8="
ROOT = Path(__file__).resolve().parents[1]
DEST = ROOT / "src/internal/kubai"


def generate():
    module = json.loads(subprocess.check_output(["go", "mod", "download", "-json", MODULE]))
    if module["Sum"] != CHECKSUM:
        raise ValueError("Unexpected Kubai module checksum")
    source = Path(module["Dir"])
    flat = DEST / "internal/flat"
    layered = DEST / "internal/layered"
    flat.mkdir(parents=True, exist_ok=True)
    layered.mkdir(parents=True, exist_ok=True)
    for name in ["bend", "cut", "line", "motion", "icon"]:
        code = (source / f"internal/flat/{name}.go").read_text()
        if name == "icon":
            code = code[:code.index("var zeroColor color")]
        (flat / f"{name}_gen.go").write_text(code.rstrip() + "\n")
    for name in ["data", "color"]:
        code = (source / f"kubai/{name}_gen.go").read_text()
        (layered / f"{name}_gen.go").write_text(code.replace("package kubai\n", "package layered\n"))

    catalog = []
    for style in ["line", "duotone"]:
        code = (source / style / "icons_gen.go").read_text()
        icons = re.findall(r'flat.Load\(&\w+, "([^"]+)", `([^`]+)`\)', code)
        if len(icons) != int(re.search(r"const Count = (\d+)", code)[1]):
            raise ValueError(f"Incomplete {style} catalog")
        for name, blob in icons:
            catalog.append((style, name, "".join(blob.split())))
    code = (source / "kubai/icons_gen.go").read_text()
    for family, blob in re.findall(r"const (\w+Data) = `([^`]+)`", code):
        catalog.append(("family", family, "".join(blob.split())))
    families = {name: family for family, name in re.findall(r'\.icon\((\w+), "([^"]+)"\)', code)}
    entries = (source / "all/all_gen.go").read_text()
    for name, label, category in re.findall(r'\{"([^"]+)", "\w+", "([^"]*)", "[^"]*", "([^"]+)", kubai\.\w+\}', entries):
        catalog.append(("color", name, families.pop(name), label, category))
    if families:
        raise ValueError(f"Unmatched entries: {list(families)[:5]}")
    (DEST / "icons.tsv").write_text("".join("\t".join(row) + "\n" for row in catalog))
    notices = [MODULE, *( (source / path).read_text() for path in
                ["LICENSE", "licenses/kubai-icons.txt", "licenses/go-fonts.txt"] )]
    (ROOT / "resources/Kubai-Notices.txt").write_text("\n\n".join(notices).rstrip() + "\n")
    print(f"Generated {len(catalog)} records from {MODULE}")


if __name__ == "__main__":
    generate()

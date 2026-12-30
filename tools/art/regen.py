"""Regenerates every generated map, prefab and tile sheet from tools/art:
    python3 tools/art/regen.py                # into the repository
    python3 tools/art/regen.py --out DIR      # into DIR (same layout as the repo)
    python3 tools/art/regen.py --check        # regenerate into a temp dir, diff
    python3 tools/art/regen.py --check --maps-only   # without the sheets (no Pillow)
--check exits non-zero and lists the files that differ from the committed
ones, and any committed map that is neither generated here nor listed in
HAND_MADE. JOBS records each generator's exact arguments, so a map made
with positional arguments (kettle.tmj, supplies.tmj, ...) can be made
again. The sheets (worlds_sheet.py, water.py) need Pillow
(tools/art/requirements.txt); they run first, so the maps see the names in
a freshly drawn worlds.tsj."""
import argparse, filecmp, os, shutil, subprocess, sys, tempfile

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
ART = "tools/art"


class Out(str):
    """An argument that is an output path (a file or a directory), relative
    to the output root."""


class Job:
    def __init__(self, script, *args, sheet=False, seed=()):
        self.script, self.args, self.sheet = script, args, sheet
        # Files the script edits in place: copied into the output root first.
        self.seed = seed

    def argv(self, root):
        return [sys.executable, os.path.join(ROOT, ART, self.script)] + [
            os.path.join(root, a) if isinstance(a, Out) else a for a in self.args]

    def __str__(self):
        return " ".join([self.script] + [repr(a) if " " in a else a for a in self.args])


D = "assets/maps/detail"
JOBS = [
    # Tile sheets (Pillow).
    Job("worlds_sheet.py", "assets/tiles/tinybattle.png", Out("assets/tiles/worlds.png"),
        Out("assets/tilesets/worlds.tsj"), sheet=True),
    Job("water.py", "assets/tiles/tinybattle.png", Out("assets/tiles/water.png"),
        Out("assets/tilesets/water.tsj"), sheet=True),
    Job("depths.py", Out("assets/tiles/water.png"), Out("assets/tiles/depths.png"),
        Out("assets/tilesets/depths.tsj"), sheet=True),
    Job("edges.py", Out("assets/tiles/edges.png"), Out("assets/tilesets/edges.tsj"), sheet=True),
    Job("people.py", Out("assets/tiles/people.png"), Out("assets/tilesets/people.tsj"), sheet=True),
    Job("walk.py", Out("assets/tiles/walk.png"), Out("assets/tilesets/walk.tsj"), sheet=True),
    Job("country.py", Out("assets/tiles/country.png"), Out("assets/tilesets/country.tsj"), sheet=True),
    Job("icon.py", "assets/tiles", Out("web"), sheet=True),
    # Prefabs; urban.py also rewrites rpgurban.tsj's tile properties in place.
    Job("prefabs.py", Out("assets/maps/prefabs")),
    Job("urban.py", Out("assets/tilesets/rpgurban.tsj"), Out("assets/maps/prefabs"),
        seed=["assets/tilesets/rpgurban.tsj"]),
    # Patches.
    Job("greyfell.py", Out("assets/maps/patches/greyfell.tmj")),
    Job("countryside.py", Out("assets/maps/patches"), Out(D)),
    # Interiors: inn.py OUT [KEEPER DOOR TITLE MORNING SPRITE EXIT_MAP]; "-" for KEEPER
    # and DOOR makes a generated place's (a keeper spawn, a way_back exit).
    Job("inn.py", Out(D + "/inn.tmj")),
    Job("inn.py", Out(D + "/kettle.tmj"), "kettle_keeper", "kettle_door", "the Copper Kettle",
        "Morning. Odo is singing in the kitchen, badly; the stew is already on.", "odo"),
    Job("inn.py", Out(D + "/village_inn.tmj"), "-", "-", "the inn",
        "Morning. Breakfast smells drift up the stairs."),
    Job("inn.py", Out(D + "/saltmere_inn.tmj"), "saltmere_innkeeper", "inn_door", "the Gull's Rest",
        "Morning. Gulls on the roof, and the sea loud below the window.", "corwin", "saltmere"),
    Job("inn.py", Out(D + "/kelmouth_inn.tmj"), "kelmouth_innkeeper", "inn_door", "the Lantern Rest",
        "Morning, or near enough. A bell is tolling somewhere down by the water.", "bess", "kelmouth"),
    # store.py OUT [KEEPER DOOR SPRITE].
    Job("store.py", Out(D + "/store.tmj")),
    Job("store.py", Out(D + "/supplies.tmj"), "quartermaster", "supplies_door", "frida"),
    Job("store.py", Out(D + "/village_shop.tmj"), "-", "-"),
    Job("city_interiors.py", Out(D)),
    Job("cellar.py", Out(D + "/cellar.tmj")),
    # Vehicles.
    Job("train_interior.py", Out(D + "/train.tmj")),
    Job("bus_interior.py", Out(D + "/bus.tmj")),
    Job("taxi_interior.py", Out(D + "/taxi.tmj")),
    Job("ferry_interior.py", Out(D + "/ferry.tmj")),
    Job("plane_interior.py", Out(D + "/plane.tmj")),
    Job("cart_interior.py", Out(D + "/cart.tmj")),
    # Dungeons.
    Job("mine.py", Out(D)),
    Job("wild_cave.py", Out(D + "/wild_cave.tmj")),
    Job("archive.py", Out(D)),
    Job("saltmere.py", Out(D)),
    Job("kelmouth.py", Out(D)),
    Job("hollow.py", Out(D)),
    Job("counting.py", Out(D)),
]

# Maps made (or last edited) by hand in Tiled: no generator writes them, so
# they are not regenerated; edit them in Tiled.
HAND_MADE = {
    "assets/maps/detail/smithy.tmj": "Brookhaven's smithy; drawn in Tiled (no generator in history)",
    "assets/maps/patches/town.tmj": "Brookhaven; drawn in Tiled",
    "assets/maps/patches/meadow.tmj": "drawn in Tiled",
    "assets/maps/patches/isle.tmj": "drawn in Tiled",
    "assets/maps/pool/islet.tmj": "a pooled island; drawn in Tiled",
}


def run(root, maps_only):
    for job in JOBS:
        if maps_only and job.sheet:
            continue
        for path in job.args:
            if isinstance(path, Out):
                is_file = bool(os.path.splitext(path)[1])
                os.makedirs(os.path.join(root, os.path.dirname(path) if is_file else path), exist_ok=True)
        for f in job.seed:
            src, dst = os.path.join(ROOT, f), os.path.join(root, f)
            if os.path.abspath(src) != os.path.abspath(dst):
                shutil.copyfile(src, dst)
        r = subprocess.run(job.argv(root), cwd=ROOT, stdout=subprocess.DEVNULL)
        if r.returncode:
            sys.exit(f"regen: {job} failed")


def check(maps_only):
    bad = []
    with tempfile.TemporaryDirectory() as tmp:
        run(tmp, maps_only)
        made = set()
        for d, _, files in os.walk(tmp):
            for f in files:
                rel = os.path.relpath(os.path.join(d, f), tmp)
                made.add(rel)
                committed = os.path.join(ROOT, rel)
                if not os.path.exists(committed):
                    bad.append(f"not committed: {rel}")
                elif not filecmp.cmp(committed, os.path.join(tmp, rel), shallow=False):
                    bad.append(f"differs: {rel}")
    for d, _, files in os.walk(os.path.join(ROOT, "assets/maps")):
        for f in files:
            rel = os.path.relpath(os.path.join(d, f), ROOT)
            if f.endswith(".tmj") and rel not in made and rel not in HAND_MADE:
                bad.append(f"no generator, not in HAND_MADE: {rel}")
    for rel in HAND_MADE:
        if rel in made:
            bad.append(f"listed in HAND_MADE but generated: {rel}")
        elif not os.path.exists(os.path.join(ROOT, rel)):
            bad.append(f"listed in HAND_MADE but missing: {rel}")
    for b in sorted(bad):
        print(b)
    print(f"regen --check: {len(made)} files generated, {len(bad)} problems"
          + (" (sheets skipped)" if maps_only else ""))
    return 1 if bad else 0


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--out", help="write into this directory instead of the repository")
    ap.add_argument("--check", action="store_true", help="regenerate into a temp dir and diff with the repository")
    ap.add_argument("--maps-only", action="store_true", help="skip the tile sheets (they need Pillow)")
    a = ap.parse_args()
    if not a.maps_only:
        try:
            import PIL  # noqa: F401
        except ImportError:
            sys.exit("regen: the tile sheets need Pillow (pip install -r tools/art/requirements.txt), "
                     "or pass --maps-only")
    if a.check:
        sys.exit(check(a.maps_only))
    run(os.path.abspath(a.out) if a.out else ROOT, a.maps_only)


if __name__ == "__main__":
    main()

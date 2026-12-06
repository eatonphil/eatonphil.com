"""Write a redirect stub in posts/ for each of Phil's published articles and blog
posts on theconsensus.dev that does not have one yet. Existing stubs are left
alone, so titles and tags edited by hand stay as they are.

Usage: python3 scripts/sync_theconsensus.py [-n] [path/to/theconsensus.dev]
  -n  print what would be written without writing it
"""
import glob
import os
import re
import sys
from datetime import datetime

AUTHOR = "Phil Eaton"
NOTES = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SECTIONS = [("posts", "p"), ("blog", "blog")]

STUB = """# {title}
## {date}
###### {tags}

<head>
    <meta http-equiv="refresh" content="4;URL='{url}'" />
</head>

This is an external post of mine. Click
[here]({url})
if you are not redirected.
"""


def frontmatter(text):
    """Key: value lines up to the first blank line, as theconsensus.dev's build.py reads them."""
    meta = {}
    for line in text.split("\n"):
        if not line.strip() or ":" not in line:
            break
        key, val = line.split(":", 1)
        meta[key.strip().lower()] = val.strip()
    return meta


def main():
    args = sys.argv[1:]
    dry = "-n" in args
    args = [a for a in args if a != "-n"]
    src = args[0] if args else os.path.expanduser("~/theconsensus/theconsensus.dev")

    known = set()
    for stub in glob.glob(os.path.join(NOTES, "posts", "*.html")):
        known.update(re.findall(r"https://theconsensus\.dev/[^'\")\s]+", open(stub).read()))

    today = datetime.now().date()
    for section, prefix in SECTIONS:
        root = os.path.join(src, "templates", section)
        for md in sorted(glob.glob(os.path.join(root, "**", "*.md"), recursive=True)):
            meta = frontmatter(open(md).read())
            date = datetime.strptime(meta["date"], "%B %d, %Y").date()
            if meta.get("draft") == "true" or meta.get("author") != AUTHOR or date > today:
                continue

            rel = os.path.relpath(md, root)
            url = f"https://theconsensus.dev/{prefix}/{rel[:-3]}.html"
            urls = {url}
            if meta.get("renamed"):
                old = os.path.join(os.path.dirname(rel), meta["renamed"])
                urls.add(f"https://theconsensus.dev/{prefix}/{old.removesuffix('.md')}.html")
            if urls & known:
                continue

            tags = [t.strip().lower() for t in meta.get("tag", "").split(",") if t.strip()]
            tags += ["theconsensus", "external"]
            out = os.path.join(NOTES, "posts", f"{date}-{os.path.basename(md)[:-3]}.html")
            print(("would write " if dry else "wrote ") + os.path.relpath(out, NOTES))
            if not dry:
                with open(out, "w") as f:
                    f.write(STUB.format(
                        title=meta["title"],
                        date=f"{date:%B} {date.day}, {date.year}",
                        tags=",".join(dict.fromkeys(tags)),
                        url=url,
                    ))


if __name__ == "__main__":
    main()

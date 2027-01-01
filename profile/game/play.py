#!/usr/bin/env python3
"""Connect Four on the profile page: visitors play together against a small bot.

A visitor opens an issue titled "c4|<column>". The workflow runs:

    play.py play    play every open move in order, save the board, rewrite the README, note the replies
    play.py reply   (after the commit) answer and close those issues
    play.py draw    only rewrite the README from the saved board
"""
import json, os, re, subprocess, sys, tempfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
STATE, README = HERE / "state.json", HERE.parent.parent / "README.md"
REPLIES = Path(os.getenv("RUNNER_TEMP", tempfile.gettempdir())) / "c4-replies.json"
REPO = "Amin-Ettefagh/Amin-Ettefagh"
W, H, YOU, BOT = 7, 6, 1, 2
DEPTH = 5
LINES = [[(x + i * dx, y + i * dy) for i in range(4)] for x in range(W) for y in range(H) for dx, dy in ((1, 0), (0, 1), (1, 1), (1, -1))
         if 0 <= x + 3 * dx < W and 0 <= y + 3 * dy < H]


def new():
    return {"board": [[] for _ in range(W)], "you": 0, "bot": 0, "draw": 0, "moves": 0, "players": {}, "recent": [], "last": ""}


def at(b, x, y):
    return b[x][y] if y < len(b[x]) else 0


def winner(b):
    for line in LINES:
        a = at(b, *line[0])
        if a and all(at(b, x, y) == a for x, y in line):
            return a
    return 0


def full(b):
    return all(len(c) == H for c in b)


def value(b):
    total = 3 * (b[3].count(BOT) - b[3].count(YOU))
    for line in LINES:
        cells = [at(b, x, y) for x, y in line]
        mine, yours = cells.count(BOT), cells.count(YOU)
        if mine and not yours:
            total += (0, 1, 6, 30)[mine]
        elif yours and not mine:
            total -= (0, 1, 6, 30)[yours]
    return total


def search(b, who, depth, lo, hi):
    w = winner(b)
    if w:
        return (10000 + depth) * (1 if w == BOT else -1), None
    if full(b):
        return 0, None
    if not depth:
        return value(b), None
    best, move = None, None
    for x in (3, 2, 4, 1, 5, 0, 6):
        if len(b[x]) == H:
            continue
        b[x].append(who)
        v, _ = search(b, 3 - who, depth - 1, lo, hi)
        b[x].pop()
        if best is None or (v > best if who == BOT else v < best):
            best, move = v, x
        if who == BOT:
            lo = max(lo, v)
        else:
            hi = min(hi, v)
        if lo >= hi:
            break
    return best, move


def drop(s, title, user):
    """Play one visitor move and the bot's answer; returns the reply for the visitor."""
    m = re.fullmatch(r"c4\|([1-7])", title.strip())
    if not m or not re.fullmatch(r"[A-Za-z0-9-]{1,39}(\[bot\])?", user):
        return "That is not a move I know. Please pick a column on the profile page."
    x, b = int(m[1]) - 1, s["board"]
    if len(b[x]) == H:
        return f"Column {x + 1} is already full. Please pick another one."
    b[x].append(YOU)
    s["moves"] += 1
    s["players"][user] = s["players"].get(user, 0) + 1
    s["recent"] = [[user, x + 1]] + s["recent"][:4]
    text = f"You played column {x + 1}"
    if not winner(b) and not full(b):
        _, y = search(b, BOT, DEPTH, -10**9, 10**9)
        b[y].append(BOT)
        text += f" and the bot answered with column {y + 1}"
    text += "."
    w = winner(b)
    if w or full(b):
        s["last"] = f"The last game went to {'the visitors, thanks to @' + user if w == YOU else 'the bot'}." if w else "The last game was a draw."
        text += " " + ("**You won the game!** 🎉" if w == YOU else "The bot wins this one." if w else "The board is full, so it is a draw.") + " A new game has started."
        s[{YOU: "you", BOT: "bot", 0: "draw"}[w]] += 1
        s["board"] = new()["board"]
    else:
        s["last"] = ""
    return text


def draw(s):
    b = s["board"]
    url = f"https://github.com/{REPO}/issues/new?template=game.md&title=c4%7C"
    head = " | ".join(f"[**{x + 1}**]({url}{x + 1})" if len(b[x]) < H else "-" for x in range(W))
    rows = "\n".join("| " + " | ".join("⚪🔵🟠"[at(b, x, y)] for x in range(W)) + " |" for y in reversed(range(H)))
    out = ["<div align=\"center\">", "", f"| {head} |", "|" + ":-:|" * W, rows, "", f"Visitors 🔵 **{s['you']}** : **{s['bot']}** 🟠 Bot"]
    if s["last"]:
        out += ["", s["last"].replace("@", "")]
    if s["recent"]:
        out += ["", "Latest moves: " + ", ".join(f"[{u}](https://github.com/{u.replace('[bot]', '')}) in {c}" for u, c in s["recent"])]
    out += ["", "</div>"]
    text = README.read_text()
    text, n = re.subn(r"(<!-- game -->\n).*?(\n<!-- /game -->)", lambda m: m[1] + "\n".join(out) + m[2], text, flags=re.S)
    if n != 1:
        sys.exit("game markers not found in README.md")
    README.write_text(text)


def gh(*args):
    return subprocess.run(("gh", *args), check=True, capture_output=True, text=True).stdout


def main():
    cmd = sys.argv[1]
    if cmd == "reply":
        for number, text in json.loads(REPLIES.read_text()):
            gh("issue", "close", str(number), "--comment", f"{text}\n\n[Back to the board](https://github.com/Amin-Ettefagh#play-connect-four)")
        return
    s = json.loads(STATE.read_text()) if STATE.exists() else new()
    if cmd == "play":
        # every open move, so none is lost when several arrive at once
        issues = json.loads(gh("issue", "list", "--state", "open", "--limit", "100", "--json", "number,title,author"))
        moves = sorted((i for i in issues if i["title"].startswith("c4|")), key=lambda i: i["number"])
        REPLIES.write_text(json.dumps([[i["number"], drop(s, i["title"], i["author"]["login"])] for i in moves]))
    STATE.write_text(json.dumps(s, indent=1) + "\n")
    draw(s)


if __name__ == "__main__":
    main()

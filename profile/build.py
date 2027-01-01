#!/usr/bin/env python3
"""Draws every image of the profile README. Standard library only.

    python profile/build.py           redraw with the saved GitHub data
    python profile/build.py --live    fetch fresh GitHub data first (the daily workflow does this)
"""
import base64, datetime as dt, hashlib, html, json, os, re, sys, urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SRC, OUT = ROOT / "profile/src", ROOT / "profile/svg"
USER = "Amin-Ettefagh"
C = json.loads((ROOT / "content/en.json").read_text())
ICONS = json.loads((ROOT / "content/icons.json").read_text())
FONT = base64.b64encode((SRC / "mono.woff2").read_bytes()).decode()
THEMES = {
    "dark": dict(bg="#0d1117", bar="#161b22", line="#30363d", text="#c9d1d9", dim="#8b949e", head="#f0f6fc", blue="#58a6ff", green="#3fb950",
                 orange="#ffa657", pink="#ff7b72", purple="#d2a8ff", heat=["#161b22", "#0e4429", "#006d32", "#26a641", "#39d353"]),
    "light": dict(bg="#ffffff", bar="#f6f8fa", line="#d0d7de", text="#24292f", dim="#57606a", head="#0d1117", blue="#0969da", green="#1a7f37",
                  orange="#953800", pink="#cf222e", purple="#8250df", heat=["#ebedf0", "#9be9a8", "#40c463", "#30a14e", "#216e39"]),
}
E = html.escape
MARKUP = {"HTML", "CSS", "SCSS", "Jupyter Notebook"}  # size says little about these, so the language bar leaves them out


# ---------------------------------------------------------------- data

def fetch(url, data=None):
    headers = {"User-Agent": "profile-readme", "Accept": "application/json" if "api." in url else "text/html"}
    token = os.getenv("GITHUB_TOKEN")
    if token and url.startswith("https://api.github.com/"):
        headers["Authorization"] = "Bearer " + token
    req = urllib.request.Request(url, json.dumps(data).encode() if data else None, headers)
    with urllib.request.urlopen(req, timeout=30) as r:
        return r.read().decode()


def contributions():
    """{date: count} for the last year, from GraphQL when a token is present and from the public page otherwise."""
    if os.getenv("GITHUB_TOKEN"):
        q = 'query{user(login:"%s"){contributionsCollection{contributionCalendar{weeks{contributionDays{date contributionCount}}}}}}' % USER
        try:
            weeks = json.loads(fetch("https://api.github.com/graphql", {"query": q}))["data"]["user"]["contributionsCollection"]["contributionCalendar"]["weeks"]
            return {d["date"]: d["contributionCount"] for w in weeks for d in w["contributionDays"]}
        except (OSError, KeyError, TypeError, ValueError) as e:
            print("GraphQL failed, reading the public page:", e)
    page = fetch(f"https://github.com/users/{USER}/contributions")
    tips = dict(re.findall(r'<tool-tip[^>]*for="([^"]+)"[^>]*>([^<]+)<', page))
    days = {}
    for date, cell in re.findall(r'data-date="([\d-]+)" id="([^"]+)"', page):
        n = re.match(r"([\d,]+) contribution", tips.get(cell, ""))
        days[date] = int(n[1].replace(",", "")) if n else 0
    return days


def live():
    user = json.loads(fetch(f"https://api.github.com/users/{USER}"))
    repos = [r for r in json.loads(fetch(f"https://api.github.com/users/{USER}/repos?per_page=100")) if not r["fork"]]
    langs = {}
    for r in repos:
        for k, v in json.loads(fetch(r["languages_url"])).items():
            langs[k] = langs.get(k, 0) + v
    days = contributions()
    if len(days) < 300:
        sys.exit("contribution data looks incomplete; keeping the old images")
    return {"repos": user["public_repos"], "followers": user["followers"], "stars": sum(r["stargazers_count"] for r in repos),
            "languages": dict(sorted(((k, v) for k, v in langs.items() if k not in MARKUP), key=lambda x: -x[1])[:12]), "days": dict(sorted(days.items()))}


def streaks(days):
    best = run = 0
    for n in days.values():
        run = run + 1 if n else 0
        best = max(best, run)
    values = list(days.values())
    if values and not values[-1]:
        values.pop()  # today is not over yet
    now = 0
    for n in reversed(values):
        if not n:
            break
        now += 1
    return now, best


# ---------------------------------------------------------------- drawing

def svg(w, h, body, css="", label=""):
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w} {h}" width="{w}" height="{h}" role="img" aria-label="{E(label)}"><style>'
            f'@font-face{{font-family:M;src:url(data:font/woff2;base64,{FONT}) format("woff2");font-weight:400 700}}'
            f'text{{font-family:M,ui-monospace,Menlo,Consolas,monospace;white-space:pre}}{css}'
            f'@media(prefers-reduced-motion:reduce){{*{{animation:none!important;opacity:1}}}}</style>{body}</svg>\n')


def window(w, h, t, title):
    dots = "".join(f'<circle cx="{22 + i * 20}" cy="19" r="6" fill="{c}"/>' for i, c in enumerate(("#ff5f57", "#febc2e", "#28c840")))
    return (f'<rect x=".5" y=".5" width="{w - 1}" height="{h - 1}" rx="10" fill="{t["bg"]}" stroke="{t["line"]}"/>'
            f'<path d="M1 38V11A10 10 0 0 1 11 1H{w - 11}A10 10 0 0 1 {w - 1} 11V38z" fill="{t["bar"]}"/><path d="M1 38.5H{w - 1}" stroke="{t["line"]}"/>{dots}'
            f'<text x="{w / 2}" y="24" font-size="13" fill="{t["dim"]}" text-anchor="middle">{E(title)}</text>')


def prompt(x, y, t, cmd, size=15, cls=""):
    return (f'<text x="{x}" y="{y}" font-size="{size}" class="{cls}"><tspan fill="{t["green"]}" font-weight="700">amin</tspan><tspan fill="{t["dim"]}">:</tspan>'
            f'<tspan fill="{t["blue"]}" font-weight="700">~</tspan><tspan fill="{t["dim"]}">$ </tspan><tspan fill="{t["head"]}">{E(cmd)}</tspan></text>')


def terminal(name, t, d, small):
    """A neofetch-like introduction next to a portrait in characters."""
    now, best = streaks(d["days"])
    info = [("Role", "Software Engineer"), ("Now", "Full-Stack at Daria"), ("Focus", "Backend and AI agents"), ("Coding since", "2023, professionally"),
            ("Studies", "M.Sc. Software Engineering"), ("Interest", "AI in healthcare"), None,
            ("Languages", "Python, Go, TypeScript, SQL"), ("Backend", "Django, FastAPI, RabbitMQ"), ("AI", "LLM, RAG, LangGraph, OpenCV"),
            ("Data", "PostgreSQL, MongoDB, Redis"), ("Frontend", "React, Next.js"), ("Ops", "Docker, Kubernetes, Linux"), None,
            ("Repositories", f"{d['repos']} public"), ("Contributions", f"{sum(d['days'].values())} in the last year"), ("Best streak", f"{best} days")]
    art = json.loads((SRC / "portrait.json").read_text())[name]
    w, size = (460, 14.5) if small else (900, 15)
    ax, ay, step = (38, 92, 10.4) if small else (26, 98, 11.6)
    fs = 9.6 if small else 10.6
    ix, iy, gap = (26, ay + len(art) * step + 34, 23) if small else (474, 100, 23.4)
    b = []
    for i, row in enumerate(art):
        if row.strip():
            b.append(f'<text x="{ax}" y="{ay + i * step:.1f}" font-size="{fs}" fill="{t["head"]}" class="l" style="animation-delay:{.7 + i * .035:.2f}s">{E(row)}</text>')
    b.append(f'<text x="{ix}" y="{iy}" font-size="{size + 1}" font-weight="700" class="l" style="animation-delay:.8s"><tspan fill="{t["green"]}">amin</tspan><tspan fill="{t["dim"]}">@</tspan><tspan fill="{t["blue"]}">ettefagh</tspan></text>')
    y = iy + 10
    b.append(f'<path d="M{ix} {y}h{w - ix - 26}" stroke="{t["line"]}" class="l" style="animation-delay:.9s"/>')
    for i, row in enumerate(info):
        if row is None:
            y += 11
            continue
        y += gap
        b.append(f'<text x="{ix}" y="{y:.1f}" font-size="{size}" class="l" style="animation-delay:{1 + i * .09:.2f}s"><tspan fill="{t["orange"]}" font-weight="700">{E(row[0])}</tspan><tspan fill="{t["dim"]}">: </tspan><tspan fill="{t["text"]}">{E(row[1])}</tspan></text>')
    y += 20
    for i, c in enumerate((t["pink"], t["orange"], "#e3b341", t["green"], t["blue"], t["purple"], t["dim"], t["head"])):
        b.append(f'<rect x="{ix + i * 27}" y="{y:.0f}" width="27" height="14" fill="{c}" class="l" style="animation-delay:{2.7 + i * .05:.2f}s"/>')
    h = int(max(y + 14, ay + len(art) * step) + 52)
    end = h - 22
    cmd = "neofetch"
    b.append(prompt(26, 66, t, cmd, cls="type"))
    b.append(f'<g class="l" style="animation-delay:3.2s">{prompt(26, end, t, "")}<rect x="{26 + 8 * 9 - 9}" y="{end - 14}" width="9" height="18" fill="{t["head"]}" class="cur"/></g>')
    css = ("@keyframes in{from{opacity:0;transform:translateY(5px)}}@keyframes cur{50%{opacity:0}}@keyframes ty{from{clip-path:inset(0 100% 0 0)}to{clip-path:inset(0 0 0 0)}}"
           ".l{animation:in .4s both}.cur{animation:cur 1.1s step-end infinite}.type{animation:ty .7s steps(16) both}")
    return svg(w, h, window(w, h, t, "amin@ettefagh: ~") + "".join(b), css, "Terminal: Amin Ettefagh, software engineer, backend and AI")


def stack(t):
    """Two endless rows of technology logos."""
    items = C["stack"]
    half, tile = len(items) // 2, 92
    rows, w = (items[:half], items[half:]), 900
    b = []
    for r, row in enumerate(rows):
        cells = ""
        for i, x in enumerate(row * 2):
            X = i * tile
            cells += (f'<g transform="translate({X} 0)"><rect x="6" y="0" width="80" height="80" rx="14" fill="{t["bar"]}" stroke="{t["line"]}"/>'
                      f'<path transform="translate(30 14) scale(1.35)" fill="{t["head"]}" d="{ICONS[x["icon"]]}"/><text x="46" y="68" font-size="10.5" text-anchor="middle" fill="{t["dim"]}">{E(x["name"])}</text></g>')
        b.append(f'<g transform="translate(0 {8 + r * 94})"><g class="r{r}">{cells}</g></g>')
    span = half * tile
    css = f"@keyframes a{{to{{transform:translateX(-{span}px)}}}}@keyframes b{{from{{transform:translateX(-{span}px)}}}}.r0{{animation:a 34s linear infinite}}.r1{{animation:b 34s linear infinite}}"
    fade = (f'<defs><linearGradient id="g"><stop offset="0" stop-color="#fff" stop-opacity="0"/><stop offset=".07" stop-color="#fff"/><stop offset=".93" stop-color="#fff"/><stop offset="1" stop-color="#fff" stop-opacity="0"/></linearGradient>'
            f'<mask id="m"><rect width="{w}" height="200" fill="url(#g)"/></mask></defs>')
    return svg(w, 192, fade + f'<g mask="url(#m)">{"".join(b)}</g>', css, "Technologies: " + ", ".join(x["name"] for x in items))


def card(p):
    """A project card; always dark because the screenshots are."""
    pic = base64.b64encode((ROOT / f"static/img/p-{p['slug']}-400.webp").read_bytes()).decode()
    words, lines = p["sub"].split(" "), [""]
    for word in words:
        if len(lines[-1]) + len(word) > 25:
            lines.append("")
        lines[-1] = (lines[-1] + " " + word).strip()
    b = (f'<defs><clipPath id="c"><rect width="440" height="210" rx="12"/></clipPath><linearGradient id="g"><stop offset=".46" stop-color="#0d1117"/><stop offset=".86" stop-color="#0d1117" stop-opacity="0"/></linearGradient>'
         f'<linearGradient id="s"><stop stop-color="#58a6ff"/><stop offset="1" stop-color="#d2a8ff"/></linearGradient></defs>'
         f'<g clip-path="url(#c)"><rect width="440" height="210" fill="#0d1117"/><image x="196" y="-17" width="244" height="244" href="data:image/webp;base64,{pic}" class="z"/><rect width="440" height="210" fill="url(#g)"/></g>'
         f'<text x="24" y="52" font-size="24" font-weight="700" fill="#f0f6fc">{E(p["name"])}</text>')
    for i, line in enumerate(lines[:3]):
        b += f'<text x="24" y="{80 + i * 20}" font-size="13.5" fill="#c9d1d9">{E(line)}</text>'
    for i, name in enumerate(p["tech"][:4]):
        b += f'<text x="{24 + (i % 2) * 106}" y="{164 + i // 2 * 21}" font-size="12" fill="#8b949e"><tspan fill="#58a6ff">#</tspan>{E(name)}</text>'
    b += '<rect x="1" y="1" width="438" height="208" rx="12" fill="none" stroke="#30363d" stroke-width="1.5"/><rect x="1" y="1" width="438" height="208" rx="12" fill="none" stroke="url(#s)" stroke-width="2" pathLength="100" class="e"/>'
    css = ("@keyframes e{to{stroke-dashoffset:-100}}.e{stroke-dasharray:18 82;animation:e 7s linear infinite}"
           "@keyframes z{50%{transform:scale(1.07)}}.z{transform-origin:318px 105px;animation:z 12s ease-in-out infinite}")
    return svg(440, 210, b, css, f'{p["name"]}: {p["sub"]}')


def career(t, small):
    """Work and studies as `git log --graph`."""
    jobs, edu = C["jobs"], C["edu"]
    rows = [(1, edu[0]["title"], edu[0]["org"], edu[0]["dates"], "HEAD -> education"), (0, jobs[0]["title"], jobs[0]["company"], jobs[0]["dates"], "HEAD -> work"),
            (0, jobs[1]["title"], jobs[1]["company"], jobs[1]["dates"], ""), (0, jobs[2]["title"], jobs[2]["company"], jobs[2]["dates"], ""),
            (0, jobs[3]["title"], jobs[3]["company"], jobs[3]["dates"], ""), (1, edu[1]["title"], edu[1]["org"], edu[1]["dates"], "")]
    w, x0, lane, top, gap = (460, 30, 26, 112, 84) if small else (900, 40, 34, 116, 62)
    col = (t["blue"], t["purple"])
    last = top + gap * (len(rows) - 1)
    h, tx = last + 62 + gap // 2, x0 + lane * 2 + 2
    root = last + gap // 2 + 8
    b = [prompt(26, 68, t, "git log --graph --all", cls="type")]
    b.append(f'<path d="M{x0} {root}V{top + gap}" stroke="{col[0]}" class="d"/><path d="M{x0} {root}C{x0} {root - 22} {x0 + lane} {root - 12} {x0 + lane} {last}V{top}" stroke="{col[1]}" class="d"/>')
    b.append(f'<circle cx="{x0}" cy="{root}" r="5" fill="{t["dim"]}"/><text x="{tx}" y="{root + 5}" font-size="13" fill="{t["dim"]}">Initial commit: curiosity</text>')
    for i, (ln, title, org, dates, ref) in enumerate(rows):
        y, sha = top + i * gap, hashlib.sha1((title + org).encode()).hexdigest()[:7]
        fx = f'style="animation-delay:{1.3 - .12 * i + .5:.2f}s"'
        b.append(f'<g class="n" {fx}><circle cx="{x0 + lane * ln}" cy="{y}" r="7" fill="{t["bg"]}" stroke="{col[ln]}" stroke-width="3"/></g>')
        tag = f'<tspan fill="{t["green"]}"> ({ref})</tspan>' if ref else ""
        if small:
            short = org.replace("Islamic Azad University, ", "IAU, ").replace(" Branch", "")
            b.append(f'<g class="l" {fx}><text x="{tx}" y="{y - 12}" font-size="12.5"><tspan fill="{t["orange"]}">{sha}</tspan>{tag}</text><text x="{tx}" y="{y + 8}" font-size="14" font-weight="700" fill="{t["head"]}">{E(title)}</text>'
                     f'<text x="{tx}" y="{y + 27}" font-size="12.5" fill="{t["dim"]}">{E(short)}, {E(dates)}</text></g>')
        else:
            b.append(f'<g class="l" {fx}><text x="{tx}" y="{y - 2}" font-size="15"><tspan fill="{t["orange"]}">{sha}</tspan><tspan fill="{t["head"]}" font-weight="700"> {E(title)}</tspan>{tag}</text>'
                     f'<text x="{tx + 72}" y="{y + 19}" font-size="13.5" fill="{t["dim"]}">{E(org)}  {E(dates)}</text></g>')
    css = ("@keyframes d{from{stroke-dashoffset:900}to{stroke-dashoffset:0}}.d{fill:none;stroke-width:3;stroke-dasharray:900;animation:d 2.2s ease-out both}"
           "@keyframes in{from{opacity:0;transform:translateX(-8px)}}.l,.n{animation:in .5s both}@keyframes ty{from{clip-path:inset(0 100% 0 0)}to{clip-path:inset(0 0 0 0)}}.type{animation:ty .9s steps(28) both}")
    return svg(w, h, window(w, h, t, "career.git") + "".join(b), css, "Career: " + "; ".join(f"{r[1]}, {r[2]}, {r[3]}" for r in rows))


LANG = {"Python": "#3572A5", "JavaScript": "#f1e05a", "TypeScript": "#3178c6", "HTML": "#e34c26", "CSS": "#663399", "Go": "#00ADD8", "Jupyter Notebook": "#DA5B0B",
        "PowerShell": "#5391FE", "Shell": "#89e051", "C#": "#178600", "Dockerfile": "#384d54", "SCSS": "#c6538c", "Batchfile": "#C1F12E", "Vue": "#41b883"}


def activity(t, d, small):
    """The contribution calendar with a light wave running over it, plus streaks and languages."""
    days = list(d["days"].items())
    weeks, week = [], []
    for date, n in days:
        if week and dt.date.fromisoformat(date).weekday() == 6:
            weeks.append(week)
            week = []
        week.append((date, n))
    weeks.append(week)
    if small:
        weeks = weeks[-26:]
    w, pitch = (460, 15.6) if small else (900, 15.9)
    x0, y0, size = (w - len(weeks) * pitch + 3) / 2, 84, pitch - 3.2
    top = max(n for _, n in days) or 1
    level = lambda n: 0 if not n else 1 if n < 3 else 2 if n < 8 else 3 if n < max(16, top / 3) else 4
    b, month = [], ""
    for i, wk in enumerate(weeks):
        m = dt.date.fromisoformat(wk[0][0])
        if m.strftime("%b") != month and m.day <= 7 and i < len(weeks) - 2:
            b.append(f'<text x="{x0 + i * pitch:.1f}" y="{y0 - 9}" font-size="11.5" fill="{t["dim"]}">{m:%b}</text>')
        month = m.strftime("%b")
        for date, n in wk:
            j = (dt.date.fromisoformat(date).weekday() + 1) % 7
            b.append(f'<rect x="{x0 + i * pitch:.1f}" y="{y0 + j * pitch:.1f}" width="{size:.1f}" height="{size:.1f}" rx="3" fill="{t["heat"][level(n)]}" class="{"c" if n else "o"}" style="animation-delay:{(i + j) * .05:.2f}s"/>')
    now, best = streaks(d["days"])
    y = y0 + 7 * pitch + 40
    stats = [(sum(n for _, n in days), "contributions"), (sum(1 for _, n in days if n), "active days"), (now, "day streak"), (best, "best streak")]
    for i, (n, label) in enumerate(stats):
        cols = 2 if small else 4
        X, Y = w / cols * (i % cols + .5), y + i // cols * 58
        b.append(f'<text x="{X}" y="{Y}" font-size="25" font-weight="700" fill="{t["head"]}" text-anchor="middle">{n}</text><text x="{X}" y="{Y + 19}" font-size="12.5" fill="{t["dim"]}" text-anchor="middle">{label}</text>')
    y += (58 if small else 0) + 48
    langs = list(d["languages"].items())[:5]
    total, X, W = sum(v for _, v in langs), x0, w - 2 * x0
    b.append(f'<clipPath id="b"><rect x="{x0:.1f}" y="{y}" width="{W:.1f}" height="10" rx="5"/></clipPath><g clip-path="url(#b)"><g class="g">')
    for k, v in langs:
        b.append(f'<rect x="{X:.1f}" y="{y}" width="{W * v / total + .5:.1f}" height="10" fill="{LANG.get(k, t["dim"])}"/>')
        X += W * v / total
    b.append("</g></g>")
    for i, (k, v) in enumerate(langs):
        cols = 2 if small else 3
        X, Y = x0 + i % cols * W / cols, y + 34 + i // cols * 22
        b.append(f'<circle cx="{X + 5:.1f}" cy="{Y - 4}" r="5" fill="{LANG.get(k, t["dim"])}"/><text x="{X + 17:.1f}" y="{Y}" font-size="12.5" fill="{t["text"]}">{E(k)} <tspan fill="{t["dim"]}">{v / total:.0%}</tspan></text>')
    h = int(y + 34 + (2 if small else 1) * 22 + 22)
    css = (f"@keyframes w{{0%,82%,100%{{transform:none;filter:none}}90%{{transform:scale(1.28);filter:brightness(1.5)}}}}.c{{transform-box:fill-box;transform-origin:center;animation:w 6s ease-in-out infinite}}"
           f"@keyframes g{{from{{transform:scaleX(0)}}}}.g{{transform-origin:{x0:.0f}px 0;animation:g 1.4s ease-out both}}")
    return svg(w, h, window(w, h, t, "activity, last 12 months") + "".join(b), css, ", ".join(f"{n} {k}" for n, k in stats))


def icon(path, brand="#f0f6fc"):
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 44 44" width="44" height="44"><rect x=".5" y=".5" width="43" height="43" rx="11" fill="#161b22" stroke="#30363d"/>'
            f'<path transform="translate(11 11) scale(.917)" fill="{brand}" d="{path}"/></svg>\n')


def button(text, path, main=False):
    w = int(len(text) * 8.7 + 62)
    fill, fg, line = ("#1f6feb", "#ffffff", "#388bfd") if main else ("#21262d", "#f0f6fc", "#30363d")
    return svg(w, 40, f'<rect x=".5" y=".5" width="{w - 1}" height="39" rx="8" fill="{fill}" stroke="{line}"/><path transform="translate(15 11) scale(.75)" fill="{fg}" d="{path}"/><text x="43" y="25" font-size="14" font-weight="700" fill="{fg}">{E(text)}</text>', "", text)


def main():
    cache = SRC / "github.json"
    if "--live" in sys.argv:
        cache.write_text(json.dumps(live(), indent=1) + "\n")
    d = json.loads(cache.read_text())
    files = {"stack": {k: stack(t) for k, t in THEMES.items()}}
    for name, draw in (("terminal", lambda k, t, s: terminal(k, t, d, s)), ("career", lambda k, t, s: career(t, s)), ("activity", lambda k, t, s: activity(t, d, s))):
        files[name] = {k + s: draw(k, t, bool(s)) for k, t in THEMES.items() for s in ("", "-small")}
    OUT.mkdir(parents=True, exist_ok=True)
    for name, versions in files.items():
        for v, text in versions.items():
            (OUT / f"{name}-{v}.svg").write_text(text)
    for p in C["projects"]:
        (OUT / f"project-{p['slug']}.svg").write_text(card(p))
    for s in C["social"]:
        (OUT / f"icons/{s['icon']}.svg").write_text(icon(ICONS[s["icon"]]))
    for name, text, i, first in (("website", "aminettefagh.ir", "l-layout", True), ("resume", "Résumé", "l-layers", False), ("email", "Email", "l-envelope", False), ("linkedin", "LinkedIn", "linkedin", False), ("telegram", "Telegram", "telegram", False)):
        (OUT / f"button-{name}.svg").write_text(button(text, ICONS[i] if i in ICONS else EXTRA[i], first))


EXTRA = {"l-layers": "M6 1h9l5 5v17H6zM14 2.5V7h4.5zM9 11h8v1.6H9zm0 4h8v1.6H9zm0 4h5v1.6H9z"}

if __name__ == "__main__":
    main()

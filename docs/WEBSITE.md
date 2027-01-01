# aminettefagh.ir

Personal website of [Amin Ettefagh](https://aminettefagh.ir), in Persian (`/fa`) and English (`/en`).

One small Go program holds everything: the two pages are rendered once at start-up and served from memory, and the contact form is delivered by SMTP. There are no dependencies outside the standard library and no JavaScript framework.

| Path | What it is |
| --- | --- |
| `content/fa.json`, `content/en.json` | All texts, projects, jobs and links |
| `content/ir4.txt`, `content/ir6.txt` | Iranian IP ranges (ipdeny.com), used for the default language |
| `content/countries.json`, `static/img/flags.webp` | Dial codes and number lengths ([libphonenumber](https://github.com/google/libphonenumber)), flags ([flag-icons](https://github.com/lipis/flag-icons)) |
| `web/` | Page templates, CSS and JavaScript |
| `static/` | Images, fonts and résumé PDFs |
| `deploy/nginx.conf` | nginx virtual host |

`/` sends visitors from Iran to `/fa` and everyone else to `/en`. A language chosen with the button is remembered.

## Run

```bash
go test ./... && ADDR=127.0.0.1:18980 go run .
```

## Deploy

```bash
docker build --platform linux/amd64 -t aminettefagh-web:latest .
docker compose up -d
```

| Variable | Default |
| --- | --- |
| `ADDR` | `127.0.0.1:18980` |
| `SITE_URL` | `https://aminettefagh.ir` |
| `SMTP_ADDR` | `127.0.0.1:25` |
| `MAIL_FROM` / `MAIL_TO` | `website@aminettefagh.ir` / `contact@aminettefagh.ir` |

Layout based on the Freelancer template by [UIdeck](https://uideck.com).

© 2027 Amin Ettefagh. All rights reserved.

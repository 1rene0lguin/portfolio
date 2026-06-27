# Portafolio — Irene Olguín

Servido por un binario mínimo en Go (solo librería estándar), empaquetado en Docker,
listo para desplegarse en Railway exactamente como el proyecto `sat-reconciler`.

## Estructura

```
.
├── Dockerfile
├── go.mod
├── cmd/
│   └── server/
│       └── main.go      ← servidor HTTP (lee PORT, sirve ./web)
└── web/
    ├── index.html        ← toda la página (HTML+CSS+JS, sin build)
    └── projects.json      ← tus proyectos — edítalo, NO toques el HTML
```

## Cómo agregar un proyecto nuevo

Edita `web/projects.json` y agrega un objeto al array `projects`:

```json
{
  "name": "Nombre del proyecto",
  "tagline": "Una línea corta, tipo subtítulo",
  "description": "2-3 líneas explicando qué hace y qué problema resuelve.",
  "stack": ["Go", "PostgreSQL"],
  "url": "https://tu-proyecto.up.railway.app/",
  "status": "live",
  "year": "2026"
}
```

`status` acepta: `"live"` (punto pulsante, en producción), `"wip"` (en desarrollo), `"archived"`.
No hay límite de proyectos, la cuadrícula se ajusta sola. Después de editar, haz commit y push —
Railway redeploya solo.

## Probarlo en local

Necesitas Go instalado (1.23+):

```bash
go run ./cmd/server
# abre http://localhost:3000
```

O con Docker, igual que correría en Railway:

```bash
docker build -t portfolio .
docker run -p 8080:8080 -e PORT=8080 portfolio
# abre http://localhost:8080
```

## Desplegar en Railway (CI/CD automático, igual que sat-reconciler)

1. Sube esta carpeta a un repo de GitHub (puede ser el mismo repo del reconciler en
   otra subcarpeta, o un repo nuevo — lo más simple es un repo nuevo `portfolio`).
2. En Railway: **New Project → Deploy from GitHub repo** → selecciona el repo.
3. Railway detecta el `Dockerfile` automáticamente y lo usa para el build — no necesitas
   configurar nada más. La variable `PORT` la inyecta Railway solo, el servidor ya la lee.
4. Activa **Auto Deploy** en Settings del servicio (suele venir activado por default):
   cada `git push` a la rama configurada (normalmente `main`) dispara un build y deploy
   nuevo automáticamente — eso es tu CI/CD, sin necesidad de GitHub Actions ni YAML extra,
   tal como ya funciona con el SAT Reconciler.
5. Cuando quieras agregar un proyecto: edita `web/projects.json`, haz commit, push, y
   Railway redeploya solo con el contenido actualizado.

### Dominio
Railway te da un dominio `*.up.railway.app` gratis al desplegar (igual que
`sat-reconciler-production.up.railway.app`). Si quieres un dominio propio
(ej. `ireneolguin.dev`), se configura en el mismo servicio bajo **Settings → Networking → Custom Domain**.

## Personalización rápida
- Color de acento: variable `--accent` en el `<style>` de `web/index.html`.
- Fuentes: Google Fonts (Fraunces + Inter + Space Mono), cámbialas en el `<link>` del `<head>`.
- Healthcheck disponible en `/healthz` si quieres configurar el healthcheck de Railway explícitamente.

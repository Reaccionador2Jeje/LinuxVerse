# LinuxVerse Web

Base44-designed React interface adapted as a static Vite SPA for Cloudflare Pages.

- `/` — public project website
- `/home` — LinuxVerse Home dashboard
- API origin is configured with `VITE_LINUXVERSE_API_URL` at build time.

Run locally with `npm install && npm run dev`; build with `npm run build`.

Cloudflare Pages is connected to the `main` branch. Every push can trigger a production build from this directory.

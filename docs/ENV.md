Environment configuration for devsoc-backend-26

This project supports three environments: development, staging, production.

Common env vars (see .env.example):

- FRONTEND_URL: frontend origin (e.g. http://localhost:3000)
- BACKEND_URL: backend origin (e.g. http://localhost:8080)
- COOKIE_DOMAIN: optional override for cookie Domain (e.g. .codechefvit.com)
- ENV: one of development|staging|production

Recommended settings:

1. Development (local)

- ENV=development
- FRONTEND_URL=http://localhost:3000
- BACKEND_URL=http://localhost:8080
- COOKIE_DOMAIN= (leave empty)

Notes: In development the backend will NOT set secure cross-site cookies. Instead the backend returns tokens in JSON (or for OAuth redirect flow it will redirect back to the frontend with tokens in the URL fragment). The frontend reads tokens and stores them in memory/axios headers.

2. Staging

- ENV=staging
- FRONTEND_URL=http://localhost:3000
- BACKEND_URL=https://api.devsoc-26.upayan.dev
- COOKIE_DOMAIN=api.devsoc-26.upayan.dev

Notes: Enable HTTPS for staging backend. Cookies will be set with SameSite=None and Secure=true to allow cross-site cookie usage from the frontend origin.

3. Production

- ENV=production
- FRONTEND_URL=https://isheep.codechefvit.com
- BACKEND_URL=https://sixseven.codechefvit.com
- COOKIE_DOMAIN=.codechefvit.com # to share cookies across subdomains

Notes: Backend must be served over HTTPS. COOKIE_DOMAIN set to parent domain allows sharing cookies between `isheep.codechefvit.com` and `sixseven.codechefvit.com`.

CORS
The backend enables CORS when `ENV != production` and `FRONTEND_URL` is set. In production it assumes your proxy/ingress will handle CORS.

Frontend
Set `NEXT_PUBLIC_API_URL` to your backend URL in the frontend `.env` or deployment environment. For local development use `http://localhost:8080`.

OAuth / NextAuth

- The NextAuth flow in this repo exchanges provider tokens with the backend. The backend returns tokens in JSON which NextAuth stores in the session. In development the redirect-based OAuth flow returns tokens in the URL fragment for the client to pick up.

Security

- For staging/production ensure HTTPS is enabled and env var `SECURE=true` or the URLs use `https` so the backend will set `Secure` and `SameSite=None` on cookies.

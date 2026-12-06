# Frontend technical documentation

`frontend/src/App.tsx` defines lazy-loaded protected routes. `AuthContext` manages authentication state, `api/client.ts` adds bearer headers from browser storage, and `SocketContext` handles live invalidation. The four-digit access PIN is a current UI policy requiring business confirmation.

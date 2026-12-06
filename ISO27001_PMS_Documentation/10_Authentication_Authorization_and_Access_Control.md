# Authentication, authorization and access control

Login uses bcrypt and JWT. Failed attempts lock an account for 15 minutes after five failures. REST middleware reloads the current active user and rejects tokens issued before a password change. Role middleware is server-side. WebSocket connections now perform equivalent current-user and credential-change checks before upgrade.

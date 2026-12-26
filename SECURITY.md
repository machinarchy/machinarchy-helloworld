# Security Policy

## Reporting a vulnerability

Do not report security vulnerabilities in public issues. Use GitHub's private
vulnerability reporting for this repository.

Include the affected version, reproduction steps and potential impact. Do not
include real credentials or private keys.

## Security expectations

- The application serves one embedded page and a small health endpoint.
- The page shows the host name, the version, the system and the start time to
  everyone who can open it.
- It does not execute user input, invoke a shell, or connect to external
  services.
- Responses carry a strict Content-Security-Policy and related hardening
  headers; the container runs as non-root on a distroless base.
- Secrets and credentials must never be committed (see `.gitignore`).

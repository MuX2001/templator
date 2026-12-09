\# [AGENTS.md](http://AGENTS.md) — Templator

\## Scope & Hard Boundaries

\- **One-time scaffolder only.** Initialize project files, run passive environment checks, print downstream commands, and exit.

\- **NEVER** install, configure, modify, or wrap downstream toolchains (TeX Live, Pandoc, Node/Slidev, Python, [Draw.io](http://Draw.io)). Only detect and warn.

\- **No Python in core.** Ship as a standalone compiled cross-platform binary (`.exe` on Windows).

\## Architecture Rules

\- **Data-driven templates:** Templates and palettes must live in declarative asset directories + manifest files, never hardcoded in source logic.

\- **No invented colors:** Never make up ad-hoc HEX values. Consume only curated, source-attributed palettes via semantic tokens (e.g., `primary`, `accent`, `surface`, `text`, `categorical`).

\- **Non-conflicting delimiters:** Never use `{{ }}` for template rendering (breaks LaTeX and Vue/Slidev). Use explicit delimiters such as `[[ ]]`.

\- **CLI + TUI parity:** Every interactive wizard option (target path, template, palette) must also work via non-interactive CLI flags.

\- **Safe file I/O:** Never overwrite existing files silently. Fail fast or require explicit confirmation on path conflicts.

\## Agent Behavior

\- Do not add speculative abstractions, extra templates, or unrequested features.

\- Keep dependencies minimal; do not introduce heavy frameworks without explicit approval.

\- Before reporting done: run build, tests, and verify cross-compilation (including Windows `.exe`).

\- When requirements conflict or remain underspecified, stop and ask instead of guessing.
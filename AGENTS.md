# pdf-design — Agent instructions

## Domain & design docs

- **Glossary**: before inventing names for template/page/component/binding/schedule, read and follow [GLOSSARY.md](./GLOSSARY.md); update it when a term is resolved.
- **Product & architecture**: [docs/OVERVIEW.md](./docs/OVERVIEW.md) is the v1 design source; ADRs under [docs/adr/](./docs/adr/) record hard-to-reverse choices. Prefer aligning code with these over inventing a parallel model.
- **Local MySQL**: app must connect on startup (`config/config.yaml` from `config.example.yaml`; schema in `migrations/`). Do not commit real DB passwords.

## Dual remote sync (required)

After finishing code changes in a session, **commit and push to both remotes**. Do not stop after one remote.

| Remote | URL |
|--------|-----|
| `gitte` | `https://gitee.com/k71625/pdf-design.git` |
| `github` | `https://github.com/LlcGo/pdf-design.git` |

### When

- User finished a feature / fix / refactor, or asked to save / upload / sync / push
- You made meaningful code or config changes and the work for that request is done

### Steps (completion: both remotes report success)

1. Review `git status` and diff; stage only project files (never secrets: `.env*`, keys, credentials).
2. Commit with a concise message focused on **why**.
3. Push the current branch to **both** (`gitte`, then `github`):

```bash
git push gitte HEAD
git push github HEAD
```

4. **Retry up to 3 times per remote.** If a push fails, retry that same remote (wait briefly between attempts). Count: attempt 1 → fail → attempt 2 → fail → attempt 3. After **3 failures** on one remote, **stop retrying that remote** and tell the user clearly: which remote failed, the error message, and that 3 retries were exhausted. Still attempt the other remote if not done yet.
5. If the branch has no upstream yet, set it on first push per remote (`-u`), then keep pushing both thereafter.
6. Report both push results to the user (success, or failed-after-3-retries).

### Done when

- Local commit exists for the finished work
- Each remote either accepted the push, or you prompted the user after 3 failed attempts with the error details

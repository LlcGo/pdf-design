# pdf-design — Agent instructions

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
3. Push the current branch to **both**:

```bash
git push gitte HEAD
git push github HEAD
```

4. If the branch has no upstream yet, set it on first push per remote (`-u`), then keep pushing both thereafter.
5. Report both push results to the user.

### Done when

- Local commit exists for the finished work
- `gitte` and `github` both accepted the push (or you reported the exact failure and what blocked it)

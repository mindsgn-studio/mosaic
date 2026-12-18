# Skills

Skills are short, step-by-step procedures for the jobs you repeat in this repository. They live in `.claude/skills/<name>/SKILL.md` (Claude Code loads them by themselves from there), and they read fine as plain documentation for people and for other agents: open the file and follow it.

| Skill | Use it when | File |
| --- | --- | --- |
| `use-mosaic` | You are using mosaic's components in an app: finding one, setting props, animating from signals | [`.claude/skills/use-mosaic/SKILL.md`](.claude/skills/use-mosaic/SKILL.md) |
| `port-component` | You are porting a reacticx component to MyGo (the whole job, start to finish) | [`.claude/skills/port-component/SKILL.md`](.claude/skills/port-component/SKILL.md) |
| `add-docs-page` | A component's Go side exists and you are writing or fixing its website entry and preview | [`.claude/skills/add-docs-page/SKILL.md`](.claude/skills/add-docs-page/SKILL.md) |
| `deploy-website` | You are deploying the docs to Cloudflare, setting up CI, or rolling back | [`.claude/skills/deploy-website/SKILL.md`](.claude/skills/deploy-website/SKILL.md) |
| `verify-changes` | You are about to say a change is done | [`.claude/skills/verify-changes/SKILL.md`](.claude/skills/verify-changes/SKILL.md) |

## Component catalogue

The full list of built components, with their packages and functions, is the `components` array in `website/src/registry/index.ts` and the component list in [`README.md`](README.md). The `use-mosaic` skill keeps a short table too.

## The path of a new component

```
node tools/new-component.mjs ...      scaffold (Go, example, website entry, registry line)
        │
port-component    props → drawing → CPU fallback → tests
        │
add-docs-page     preview (WebGL/canvas) → usage → notes → e2e for what is special
        │
verify-changes    make check, and an honest account of what ran
        │
deploy-website    merge to main: CI builds the demos and deploys to Cloudflare
```

## Writing a new skill

Make a folder `.claude/skills/<kebab-name>/` with a `SKILL.md` that starts with:

```markdown
---
name: kebab-name
description: One sentence saying what it does and when to use it. Agents choose skills by this line, so make it specific.
---
```

Then numbered steps, each one something you can do and check, with the exact commands. Say what "done" looks like. Add a row to the table above.

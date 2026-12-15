import { CodeBlock } from "../components/CodeBlock";
import { Link, usePageTitle } from "../lib/router";

const INSTALL = `# from your project's root
mkdir -p .claude/skills
cp -R /path/to/mosaic/.claude/skills/use-mosaic .claude/skills/`;

const FORMAT = `---
name: kebab-name
description: One sentence saying what it does and when to use it.
---

# kebab-name

1. The first step.
2. The next step, with the command to run.`;

export const SKILLS = [
  {
    name: "use-mosaic",
    when: "You are using mosaic's components in an app: finding one, setting props, animating from signals.",
  },
  {
    name: "port-component",
    when: "You are porting a reacticx component to MyGo, start to finish.",
  },
  {
    name: "add-docs-page",
    when: "A component's Go side exists and you are writing its website entry and preview.",
  },
  {
    name: "deploy-website",
    when: "You are deploying the docs, setting up CI, or rolling back.",
  },
  {
    name: "verify-changes",
    when: "You are about to say a change is done.",
  },
];

export function Skills() {
  usePageTitle("Skills · mosaic");
  return (
    <>
      <h1>Skills</h1>
      <p className="lead">
        Skills are short, step-by-step procedures that teach an AI coding agent how to do a job in this project. They are
        plain Markdown, so people can follow them too.
      </p>

      <h2>What a skill is</h2>
      <p>
        One folder per skill, <code>.claude/skills/&lt;name&gt;/SKILL.md</code>, with a little front matter and then numbered
        steps. The <code>description</code> is what an agent reads to decide when the skill applies, so it says both what
        the skill does and when to use it.
      </p>
      <CodeBlock code={FORMAT} />

      <h2>Install</h2>
      <p>
        Copy the skill's folder into your project. Claude Code loads <code>.claude/skills/</code> by itself; another agent
        reads the same file from wherever its own skills directory is, or you can just open it.
      </p>
      <CodeBlock code={INSTALL} />

      <h2>Use</h2>
      <p>
        Ask the agent for the job, and it picks the skill by its description: <i>"add a Spectral Wave to this app"</i>. You
        can also name one (<i>"use the use-mosaic skill"</i>), or open the <code>SKILL.md</code> and follow it yourself.
      </p>
      <p>
        The repository's index is <code>SKILLS.md</code>: it lists every skill, its file, and the path of a new component
        from scaffold to deployment.
      </p>

      <h2>The skills in this repository</h2>
      <ul>
        {SKILLS.map((s) => (
          <li key={s.name}>
            <code>{s.name}</code> &mdash; {s.when}
          </li>
        ))}
      </ul>

      <h2>Writing your own</h2>
      <p>
        Make the folder, start the file as above, then write numbered steps that each say what to do, the exact command,
        and what "done" looks like. Add a row to <code>SKILLS.md</code> so the next agent finds it.
      </p>

      <p>
        Next: <Link to="/installation">Installation</Link>.
      </p>
    </>
  );
}

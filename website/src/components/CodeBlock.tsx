import { useState } from "react";

export function CodeBlock({ code, testId }: { code: string; testId?: string }) {
  const [label, setLabel] = useState("Copy");
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(code);
      setLabel("Copied");
    } catch {
      setLabel("Press Ctrl+C");
    }
    setTimeout(() => setLabel("Copy"), 1400);
  };
  return (
    <pre>
      <code data-testid={testId}>{code}</code>
      <button type="button" className="copy" onClick={copy} aria-label="Copy code">
        {label}
      </button>
    </pre>
  );
}

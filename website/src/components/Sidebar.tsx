import { Link, useRouter } from "../lib/router";
import { components } from "../registry";

function Item({ to, children }: { to: string; children: string }) {
  const { path } = useRouter();
  return (
    <Link to={to} className={`nav${path === to ? " active" : ""}`} aria-current={path === to ? "page" : undefined}>
      {children}
    </Link>
  );
}

export function Sidebar() {
  return (
    <nav className="sidebar" aria-label="Documentation">
      <Link to="/" className="brand"><span className="brand-dot" />mosaic</Link>
      <h4>Getting started</h4>
      <Item to="/">Introduction</Item>
      <Item to="/installation">Installation</Item>
      <Item to="/skills">Skills</Item>
      <h4>Components</h4>
      {components.map((c) => <Item key={c.slug} to={`/components/${c.slug}`}>{c.title}</Item>)}
    </nav>
  );
}

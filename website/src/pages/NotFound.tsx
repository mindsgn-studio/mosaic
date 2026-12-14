import { Link, usePageTitle } from "../lib/router";

export function NotFound({ path }: { path: string }) {
  usePageTitle("Not found · mosaic");
  return (
    <>
      <h1>Page not found</h1>
      <p className="lead">There is nothing at <code>{path}</code>.</p>
      <p><Link to="/" className="btn">Back to the introduction</Link></p>
    </>
  );
}

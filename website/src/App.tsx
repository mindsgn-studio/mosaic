import { Layout } from "./components/Layout";
import { matchComponentRoute, useRouter } from "./lib/router";
import { findComponent } from "./registry";
import { ComponentPage } from "./pages/ComponentPage";
import { Home } from "./pages/Home";
import { Installation } from "./pages/Installation";
import { NotFound } from "./pages/NotFound";

export function App() {
  const { path } = useRouter();
  const slug = matchComponentRoute(path);
  const def = slug ? findComponent(slug) : undefined;
  return (
    <Layout>
      {path === "/" ? <Home />
        : path === "/installation" ? <Installation />
        : def ? <ComponentPage key={def.slug} def={def} />
        : <NotFound path={path} />}
    </Layout>
  );
}

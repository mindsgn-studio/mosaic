import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type AnchorHTMLAttributes,
  type MouseEvent,
  type ReactNode,
} from "react";

// A tiny History API router: this site has a handful of routes, so a
// dependency would cost more than these ~60 lines. Static hosting must serve
// index.html for unknown paths (wrangler.jsonc does: single-page-application).

/** "/a/b/" and "/a/b?x#y" both become "/a/b"; "" becomes "/". */
export function normalizePath(p: string): string {
  const path = (p.split(/[?#]/)[0] ?? "").replace(/\/+$/, "");
  return path === "" ? "/" : path;
}

/** The component slug of "/components/<slug>", or null for any other path. */
export function matchComponentRoute(path: string): string | null {
  const m = /^\/components\/([a-z0-9]+(?:-[a-z0-9]+)*)$/.exec(normalizePath(path));
  return m ? m[1]! : null;
}

interface RouterValue {
  path: string;
  navigate(to: string): void;
}
const RouterContext = createContext<RouterValue>({ path: "/", navigate: () => {} });

export function useRouter(): RouterValue {
  return useContext(RouterContext);
}

/** `initialPath` is for server rendering and tests; in a browser the URL is the source of truth. */
export function Router({ children, initialPath }: { children: ReactNode; initialPath?: string }) {
  const [path, setPath] = useState(() =>
    normalizePath(initialPath ?? (typeof window === "undefined" ? "/" : window.location.pathname)),
  );
  useEffect(() => {
    const onPop = () => setPath(normalizePath(window.location.pathname));
    window.addEventListener("popstate", onPop);
    return () => window.removeEventListener("popstate", onPop);
  }, []);
  const navigate = useCallback((to: string) => {
    window.history.pushState(null, "", to);
    setPath(normalizePath(to));
    window.scrollTo(0, 0);
  }, []);
  const value = useMemo(() => ({ path, navigate }), [path, navigate]);
  return <RouterContext.Provider value={value}>{children}</RouterContext.Provider>;
}

type LinkProps = Omit<AnchorHTMLAttributes<HTMLAnchorElement>, "href"> & { to: string };

export function Link({ to, onClick, ...rest }: LinkProps) {
  const { navigate } = useRouter();
  const handle = (e: MouseEvent<HTMLAnchorElement>) => {
    onClick?.(e);
    if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    if (rest.target && rest.target !== "_self") return;
    e.preventDefault();
    navigate(to);
  };
  return <a {...rest} href={to} onClick={handle} />;
}

/** Sets the document title while the calling page is shown. */
export function usePageTitle(title: string): void {
  useEffect(() => {
    document.title = title;
  }, [title]);
}

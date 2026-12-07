export interface ThemeCardDef {
  id: string;
  name: string;
  crust: string;
  base: string;
  accent: string;
  text: string;
  dots: string[];
}

export const THEME_CARDS: ThemeCardDef[] = [
  {
    id: "catppuccin",
    name: "Catppuccin",
    crust: "#11111B",
    base: "#1E1E2E",
    accent: "#CBA6F7",
    text: "#CDD6F4",
    dots: ["#CBA6F7", "#89B4FA", "#A6E3A1", "#FAB387", "#F38BA8"],
  },
  {
    id: "gruvbox",
    name: "Gruvbox",
    crust: "#1D2021",
    base: "#282828",
    accent: "#FE8019",
    text: "#EBDBB2",
    dots: ["#FE8019", "#FABD2F", "#B8BB26", "#83A598", "#FB4934"],
  },
  {
    id: "nord",
    name: "Nord",
    crust: "#242933",
    base: "#2E3440",
    accent: "#88C0D0",
    text: "#ECEFF4",
    dots: ["#88C0D0", "#81A1C1", "#A3BE8C", "#EBCB8B", "#BF616A"],
  },
  {
    id: "everforest",
    name: "Everforest",
    crust: "#232A2E",
    base: "#2D353B",
    accent: "#A7C080",
    text: "#D3C6AA",
    dots: ["#A7C080", "#83C092", "#7FBBB3", "#DBBC7F", "#E67E80"],
  },
  {
    id: "rose-pine",
    name: "Rosé Pine",
    crust: "#16141F",
    base: "#191724",
    accent: "#C4A7E7",
    text: "#E0DEF4",
    dots: ["#C4A7E7", "#9CCFD8", "#F6C177", "#EBBCBA", "#EB6F92"],
  },
  {
    id: "tokyo-night",
    name: "Tokyo Night",
    crust: "#16161E",
    base: "#1A1B26",
    accent: "#7AA2F7",
    text: "#C0CAF5",
    dots: ["#7AA2F7", "#BB9AF7", "#9ECE6A", "#FF9E64", "#F7768E"],
  },
];

export const CATPPUCCIN_FLAVOURS = [
  { id: "latte", label: "Latte" },
  { id: "frappe", label: "Frappé" },
  { id: "macchiato", label: "Macchiato" },
  { id: "mocha", label: "Mocha" },
];

export const CATPPUCCIN_ACCENTS = [
  { name: "Mauve", hex: "#CBA6F7" },
  { name: "Blue", hex: "#89B4FA" },
  { name: "Pink", hex: "#F5C2E7" },
  { name: "Peach", hex: "#FAB387" },
  { name: "Green", hex: "#A6E3A1" },
  { name: "Teal", hex: "#94E2D5" },
];

export function resolveDataTheme(theme: string, flavour: string): string {
  if (theme.startsWith("catppuccin")) {
    return `catppuccin-${flavour || "mocha"}`;
  }
  return theme;
}

export function applyThemeToDocument(
  theme: string,
  flavour: string,
  accent: string,
  origin?: { x: number; y: number },
  reduceMotion?: boolean
): void {
  const root = document.documentElement;
  const resolved = resolveDataTheme(theme, flavour);

  const applyVars = () => {
    root.setAttribute("data-theme", resolved);
    if (resolved.startsWith("catppuccin-") && accent) {
      root.style.setProperty("--accent", accent);
    } else {
      root.style.removeProperty("--accent");
    }
  };

  const canViewTransition =
    !reduceMotion &&
    origin &&
    typeof document.startViewTransition === "function" &&
    !window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  if (!canViewTransition || !origin) {
    applyVars();
    return;
  }

  const maxR = Math.hypot(
    Math.max(origin.x, window.innerWidth - origin.x),
    Math.max(origin.y, window.innerHeight - origin.y)
  );

  const transition = document.startViewTransition(() => {
    applyVars();
  });

  transition.ready
    .then(() => {
      const speed = parseFloat(getComputedStyle(root).getPropertyValue("--speed") || "1") || 1;
      document.documentElement.animate(
        {
          clipPath: [
            `circle(0px at ${origin.x}px ${origin.y}px)`,
            `circle(${maxR}px at ${origin.x}px ${origin.y}px)`,
          ],
        },
        {
          duration: 600 / speed,
          easing: "cubic-bezier(0.16, 1, 0.3, 1)",
          pseudoElement: "::view-transition-new(root)",
        }
      );
    })
    .catch(() => {
      // Fallback already applied
    });
}

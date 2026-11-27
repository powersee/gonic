/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ["*.tmpl", "**/*.tmpl"],
  theme: {
    extend: {
      colors: Object.fromEntries(
        [
          "page", "surface", "input", "foreground", "heading", "muted",
          "input-text", "divider", "input-border", "link", "success",
          "success-surface", "danger", "danger-surface",
        ].map((name) => [name, `rgb(var(--color-${name}) / <alpha-value>)`]),
      ),
    },
    screens: {
      sm: "100%",
      md: `870px`,
    },
    fontFamily: {
      mono: ["Inconsolata", "monospace"],
    },
  },
};

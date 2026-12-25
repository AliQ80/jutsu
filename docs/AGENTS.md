## Development

When starting the dev server, use background mode:

```
astro dev --background
```

Manage the background server with `astro dev stop`, `astro dev status`, and `astro dev logs`.

## Documentation

Full documentation: https://docs.astro.build

Consult these guides before working on related tasks:

- [Adding pages, dynamic routes, or middleware](https://docs.astro.build/en/guides/routing/)
- [Working with Astro components](https://docs.astro.build/en/basics/astro-components/)
- [Using React, Vue, Svelte, or other framework components](https://docs.astro.build/en/guides/framework-components/)
- [Adding or managing content](https://docs.astro.build/en/guides/content-collections/)
- [Adding styles or using Tailwind](https://docs.astro.build/en/guides/styling/)
- [Supporting multiple languages](https://docs.astro.build/en/guides/internationalization/)

## GitHub Pages project site (base path)

This site is configured (`astro.config.mjs`) with `site: 'https://aliq80.github.io'` and `base: '/jutsu'` for deployment to `https://aliq80.github.io/jutsu/`.

- Internal links in Markdown/MDX should be root-relative and include the base explicitly, e.g. `/jutsu/installation/`, `/jutsu/usage/`. Astro/Starlight also auto-prefixes plain root-relative links (e.g. `/installation/`) with the configured `base`, but writing the base explicitly keeps intent clear and matches this project's convention.
- Reference static assets placed in `public/` with the base prefix as well, e.g. `/jutsu/images/foo.png`, or prefer co-located content assets (imported in frontmatter/MDX) which Astro resolves automatically regardless of base.
- Do not assume the site is hosted at `/`; avoid absolute links like `https://aliq80.github.io/...` for internal navigation — use the relative/base-aware forms above so local `astro dev` and previews under a different base still work correctly.
- The production build output directory is `dist/` (i.e. `docs/dist/` from the repository root) and is the deployable Pages artifact.

## Theme

`starlight-theme-terminal` is registered in `astro.config.mjs` as a Starlight plugin, unmodified (no custom palette, header, or theme-selector overrides). Do not add competing theme customization on top of it.

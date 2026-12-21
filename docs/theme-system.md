# ManaTomb theme system

ManaTomb keeps its site-wide color primitives in
`internal/web/assets/theme.css`. Components should use the derived semantic
roles such as `--mt-bg`, `--mt-surface`, `--mt-text`, `--mt-border`, and
`--mt-accent`; they should not copy a palette's literal colors.

## Adjust an existing theme

Edit only that theme's short `--mt-palette-*` block in `theme.css`. The shared
semantic roles below the palette blocks propagate those values throughout the
site.

Fixed semantic colors are appropriate for content whose color conveys meaning,
including mana colors, legality/error states, deck archetype tags, and the
Magic card back. Ordinary page chrome should always use a `--mt-*` role.

## Add a theme

1. Add its value, label, and description to the catalog in
   `internal/web/theme.go`.
2. Add a paired selector to `theme.css`:

   ```css
   html[data-theme="example"],
   [data-theme-preview="example"] {
     /* Define every --mt-palette-* primitive used by the other themes. */
   }
   ```

3. Run `npm run build:css` and `go test ./...`.

The settings page reads the catalog automatically, so a catalog entry and its
palette block are enough to expose a new persisted choice to signed-in users.
Unknown or missing stored values safely fall back to Tomb Brass.

The shared header/footer monogram uses the `mark` path from
`internal/web/assets/manatomb-square-logo.svg` with `currentColor`, colored by
`--mt-accent`. Keep the source mark transparent and single-color. `brand.js`
colors the browser favicon from the same accent and follows Appearance changes.

## Typography and layout

Use `--mt-font-display` for the wordmark and page titles, and the system
`--mt-font-sans` for tools and body copy. Use `--mt-page-title`, `--mt-ui`
and `--mt-caption` for the main hierarchy. Keep editable text at least 16px
on touch screens so focusing a field does not zoom the page. Use
`--mt-radius` for controls and `--mt-radius-panel` for larger surfaces.

Check shared changes at 1600, 1280, 1024 and 390 CSS pixels. Search should
stay visible when navigation moves to another row or into the menu. Check
both guest and signed-in headers. Follow a card result into a saved deck,
filter the list, open Analysis, then start Playtest and return through Game.
Check that the opening hand and return controls remain reachable by touch
and keyboard. Horizontal scrolling belongs inside the hand or table, never
on the whole document.

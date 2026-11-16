---
name: design-system
description: Beacon's look and feel for the signed-in web app, the auth pages and modals - surfaces and palette, type scale, spacing, page anatomy, sections, tables, badges, buttons, forms, empty states and copy, with the tokens, Nuxt UI defaults and building blocks that implement them. Use when building, changing or reviewing any client UI, adding a page or component, styling a table or form, or when asked how something in the app should look.
---

# Beacon design system

Beacon's console reads like a technical tool: dense 13px type, hairlines instead of boxes and shadows, raised
sections stacked on a canvas, mono for anything a machine reads, and amber only where it signals something. The theme
is amber on graphite, Hanken Grotesk and JetBrains Mono, with barely rounded corners.

Paths are relative to `control-plane-client/`.

| File                      | Holds                                                                          |
|---------------------------|--------------------------------------------------------------------------------|
| `app/assets/css/main.css` | Fonts, the `graphite` palette, the type token, surface colours, keyframes      |
| `app/app.config.ts`       | Nuxt UI colours and component defaults                                         |
| `app/components/`         | The shared [building blocks](#building-blocks) at its root; modules in folders |

This covers the signed-in app, the auth pages and every modal. The landing page (`app/components/landing/`) has its
own marketing look in Space Grotesk and keeps Nuxt UI's defaults. App shell behaviour (switchers, search, shortcuts,
the account modal) is in the client README's App shell section.

## Principles

- **Hairlines, not boxes.** Structure comes from 1px `border-default` lines between full-width slabs. No shadows, no
  cards floating in padding, no outer box around a table.
- **One gutter.** Page titles, section titles, the first table column and form fields all start 24px from the panel
  edge (16px on phones): `px-4 sm:px-6`.
- **Fill the width.** Page content stretches with the panel at every width, up to ultra-wide screens: no `max-w-*` on
  sections, forms, fields or panels. Columns side by side split the row by ratio (`flex-[3]` and `flex-[2]`), never a
  fixed width. Only modals, menus, popovers and truncated table cells cap their width.
- **Dense.** 13px text, 37px table rows, 32px controls, 48px top bar.
- **Amber is a signal:** the primary action, the active nav item, focus and selection. Never decoration.
- **Mono for machines.** Keys, IDs, actions, numbers and code are `font-mono`; everything people read is sans.
- **Barely rounded.** `--ui-radius` is `0.125rem`, so controls, badges and tiles are 3px (`rounded-md`) and modals
  and menus 4px. Full-width sections and tables stay square; only avatars and status dots are round.
- **Real or nothing.** Never show placeholder data as if it were real.

## Surfaces and palette

| Token                     | Light                    | Dark                     | Use                                                   |
|---------------------------|--------------------------|--------------------------|-------------------------------------------------------|
| `bg-canvas`               | `graphite-50`            | `graphite-950`, 30% down | Behind sections; auth page; search field              |
| `bg-default`              | white                    | `graphite-950`           | Raised: chrome, header band, tabs, sections, overlays |
| `bg-muted`, `bg-elevated` | `graphite-50`, `100`     | `graphite-900`           | Hover, menu highlight, subtle buttons, nested bars    |
| `bg-selected`             | `primary` hue, 95% light | `primary` hue, 30% light | Selected text; the active sidebar item                |
| `bg-border`               | `graphite-200`           | `graphite-800`           | Hairline colour as a fill (stat strip)                |
| `border-default`          | `graphite-200`           | `graphite-800`           | Every hairline                                        |
| `ring-accented`           | `graphite-300`           | `graphite-700`           | Control outlines (Nuxt UI's default)                  |

- Sections stack edge to edge, each with `border-b`. The canvas shows below the last one, which marks the end of the
  page.
- `graphite` is Beacon's own neutral palette, a cool grey whose `950` is `#161819`, defined shade by shade (`50` to
  `950`) in `@theme static` in `main.css`. Change a shade there to retint every surface, border and text colour.
- `--ui-bg-canvas` is defined in `main.css` for `:root`/`.light` and `.dark`, and exposed as `bg-canvas` by an
  `@theme inline` entry. In dark mode it mixes `neutral-950` with 30% black, so the canvas stays a step below the
  raised surface as it does in light mode. Dark mode's surfaces are one step deeper than Nuxt UI's (`950` to `800`).
- `--ui-bg-selected` is `--ui-primary`'s hue at a fixed lightness and chroma (`oklch(from var(--ui-primary) …)`), so
  it reads as a pale primary in light mode and a deep one in dark mode, and follows the primary if it changes. It's
  defined beside `--ui-bg-canvas` and exposed as `bg-selected` the same way. `::selection` and the active sidebar
  item both use it, so they always match.
- **Colours:** `primary` is amber (700 light, 400 dark), `neutral` is `graphite`, `success` is emerald (700 light, so
  small text stays readable on white); `error`, `warning` and `info` are Nuxt UI's.
- **Text:** `text-highlighted` for names, titles and values; `text-default` for body; `text-muted` for anything that
  must be read; `text-dimmed` only for decoration such as separators (too faint for small text on white);
  `text-primary` for signals; `text-error` for destructive headings.

## Type

`--text-sm` is 13px/20px in `main.css`, so body text, controls, navigation, menus and table cells, which Nuxt UI sets
in `text-sm`, are 13px. The signed-in pages' `sm` fields (inputs, input menus, tag inputs, date inputs, selects,
select menus and textareas) are 12px at every width: `app.config.ts` gives `sm` `text-xs`, replacing Nuxt UI's 16px
below `md`. So iOS Safari zooms in when one of them is focused; that's accepted, to keep phones as dense as desktop.
Auth pages' `lg` fields keep Nuxt UI's 16px below `md`.

| Class                                  | Size | Use                                                     |
|----------------------------------------|------|---------------------------------------------------------|
| `text-xl font-semibold`                | 20px | Auth card titles                                        |
| `text-lg font-semibold tracking-tight` | 18px | Page titles; stat values                                |
| `text-base font-semibold`              | 16px | Modal titles                                            |
| `text-sm font-semibold`                | 13px | Section titles, names in tables                         |
| `text-sm`                              | 13px | Body, controls, cells, descriptions                     |
| `text-xs font-medium text-muted`       | 12px | Captions: table heads, stat labels, nested panel labels |
| `text-xs`                              | 12px | Help, hints, errors, badges                             |

- Fonts: Hanken Grotesk (`font-sans`) and JetBrains Mono (`font-mono`), both in `@theme static`. Hanken's figures are
  tabular by default, so number columns line up.
- The landing page keeps Space Grotesk: its layout (`app/layouts/default.vue`) puts `landing` on `<html>` with
  `useHead`, and the `.landing` rule in `main.css` sets its fonts (Space Grotesk, and JetBrains Mono like the rest).
  Being on `<html>`, it covers overlays teleported to `<body>`, and it's in the server-rendered HTML, so the font never
  flashes.
- Labels are sentence-case captions in `font-sans`. 11px `font-mono` labels belong to the landing page only.
- Numbers that line up get `tabular-nums`. `tracking-tight` only on titles.

## Spacing and sizes

| Element          | Size                                                              |
|------------------|-------------------------------------------------------------------|
| Gutter           | `px-4 sm:px-6` (16 / 24px)                                        |
| Top bar          | `h-12` (48px)                                                     |
| Page header band | `min-h-14` (56px), `py-3`                                         |
| Section header   | `min-h-11`, `pt-3 pb-2`                                           |
| Section body     | `pt-2 pb-5` under a header, `py-5` without                        |
| Table head / row | 32px / at least 37px, hairline included                           |
| Controls         | `md` 32px, `sm` 28px, `xs` 24px; `lg` 36px on auth pages          |
| Signed in        | Buttons and fields, date inputs included: `sm` (28px)             |
| Nav row          | 30px                                                              |
| Icons            | 16px (`size-4`) in controls and nav                               |
| Form field gap   | `gap-4`                                                           |
| Content width    | Pages fill the panel; modals cap their own, such as `sm:max-w-xl` |

## Page anatomy

```
UDashboardPanel            body: bg-canvas, no padding, no gap (app.config)
├─ #header  UPageHeader    raised band: Title · description             [primary action]
└─ #body
   ├─ UTabs variant=link   raised tab bar, only when the page has tabs
   ├─ <dl> stat strip      optional key figures
   ├─ PanelSection         raised slab with border-b
   ├─ PanelSection
   └─                      canvas shows below
```

- **Panel:** every signed-in page renders its own `UDashboardPanel`. The parent routes (`projects/[projectKey].vue`,
  `organizations/[orgKey].vue`) render only `NuxtPage`.
- **Header band:** the `pageHeader` defaults put the title and its one-line description on one line, separated by a
  dimmed `·` from `lg`, with the description wrapping under the title on smaller screens. At most one primary action
  goes in `#links`, beside the page-level controls (the flag's Enabled switch and ⋯ menu).
- **Nested pages:** `#headline` holds a link back to the section with the same query (`← Flags`), then badges that
  identify the object (environment, type) and its `CopyableKey`.
- **Tabs:** a page made of independent sections shows them as `UTabs variant="link"`, one at a time. The defaults
  make the tab list a raised bar under the header with a 2px amber indicator. The tab lives in `?tab=`, set with
  `router.replace`; an unknown value opens the first tab. Hidden tabs unmount, so a tab loads its data only when
  opened, unless the page needs it for another tab or its header, as Access and Members & invitations do. The account
  modal follows the same rules with `?account=`.
- **A tab holding a form** stays mounted, so switching tabs keeps unsaved edits: the flag page gives `UTabs`
  `:unmount-on-hide="false"` and puts the other tab's content behind `v-if="tab === '…'"` inside its slot, so that tab
  still loads only when opened.
- **Actions per tab:** each tab's content is a titled `PanelSection` whose `#actions` hold that tab's "New" button, so
  the page header keeps only page-wide actions.
- **No settings pages.** The user's, a project's and an organization's settings open in a
  [settings modal](#forms-and-modals) over the current page.

## Sections

`PanelSection` (`app/components/PanelSection.vue`) is the slab every page body is built from: `bg-default` with a
`border-b`.

| Prop or slot  | Does                                                                                                        |
|---------------|-------------------------------------------------------------------------------------------------------------|
| `title`       | 13px semibold heading                                                                                       |
| `description` | Muted sentence on the same line as the title                                                                |
| `#header`     | Replaces the title block, for a [list toolbar](#tables) such as the flags list's filters                    |
| `#actions`    | Right-aligned: a small outline button, a `link` button ("View all →"), a view switch or a muted note        |
| `flush`       | No body padding, for a table or list that reaches the edges                                                 |
| `scroll`      | Like `flush`, and the body scrolls on its own once it's taller than the page, under a header that stays put |
| `scroller`    | Exposed: the `scroll` body's element, for a [virtualized table](#tables)                                    |
| `#bar`        | Between the header and the body, staying put while it scrolls, such as the selection bar                    |
| `fill`        | Stretches to the bottom of the page, while the section shows an empty state                                 |

- **Table section:** `scroll`, with the table and its `ListMore` inside. The page header band, any tab bar, the
  section's title or toolbar and the table's head row stay put; only the rows scroll, and `ListMore` loads the next
  page as they near the end. The section keeps its natural height, with the canvas below, until the rows outgrow the
  page. A page whose only content is one table uses an untitled section, so the table starts right under the header
  band.
- **Long forms** (the flag page): one section per group, fields filling the section, and a sticky action bar after
  the last one: `sticky bottom-0 z-10 -mt-px border-y border-default bg-default px-4 py-3 sm:px-6`.
- **Action bar with notes** (a version's or a change request's detail): the sticky bar adds `flex flex-wrap
  items-center justify-between gap-x-4 gap-y-2`, its notes, a lock note included, stack in a
  `flex min-w-0 flex-1 basis-64 flex-col gap-1 text-xs text-muted` column on the left, and only the buttons sit on
  the right (`ms-auto`), so a wrapped bar never leaves a note right-aligned under another.
- **Columns that scroll on their own** (the flag page): the page's panel doesn't scroll
  (`UDashboardPanel :ui="{ body: 'overflow-hidden' }"`), and its `UTabs` fill the rest of it, as link tabs do by
  default, so the header band and the tab bar stay put. Each tab's content
  is a `flex min-h-0 flex-1 flex-col xl:flex-row` wrapper whose columns are `min-h-0 overflow-y-auto` and, from `xl`,
  `xl:max-h-full xl:self-start`: each keeps its natural height, with the canvas below, and scrolls under the pointer
  once it's taller than the window. A long form's action bar sticks to the bottom of its own column.
- **Side panel** (the flag page's Test): a `PanelSection` beside a long form, in a scrolling-columns wrapper. From
  `xl` the form is `xl:flex-[3]` and the panel `xl:flex-[2] xl:min-w-96 xl:border-s xl:border-default`, so both grow
  with the window and their fields with them. Below `xl` the panel is `max-xl:hidden`, and an outline `xl:hidden`
  button in the header opens the same content in a `USlideover` from the right, with `:unmount-on-hide="false"` so
  its state survives closing. The content sets its own `text-sm`, since the slideover renders outside the panel. It
  sits outside the form's `UForm`, so a read-only form doesn't disable it.
- **Side panel with an action bar** (Compare environments' promotion preview): the panel fills its column instead of
  keeping its natural height (no `xl:self-start`), its `PanelSection` is `flex flex-col` and the sticky bar is
  `mt-auto` rather than `-mt-px`, so the button sits at the bottom of the window however short the content. In the
  slideover the panel takes `min-h-full` for the same.
- **Collapsible list** (the promotion preview's flags): a `UAccordion` under a `border-t border-default`, one item
  open at a time. Each row is the accordion's button: the name in `font-semibold text-highlighted`, the key as plain
  `font-mono text-xs text-muted` text, never a `CopyableKey` (a button can't hold a button), and a muted one-line
  summary or a badge at the end, all truncating. The detail goes in `#body`. The item a user just added opens and the
  others collapse.
- **Before and after** (`FlagVersionChange.vue`): a field's label with a badge (Changed neutral, Added and Removed as
  [effect badges](#badges)), then two columns from `sm`, each a caption ("Version 5") over the value in a
  `rounded-md border border-default` box, mono code on `bg-muted/40`. A side that lacks the field shows a dashed box.
  Change requests reuse it with their own captions ("When requested", "Requested"), and its `expression` kind shows
  a segment's rule.
- **Nested panel**, inside a modal or a section only (policy statements, rollout steps):
  `overflow-hidden rounded-md border border-default`, a bar with `border-b border-default bg-muted/40 px-4 py-2.5`
  and a caption label, then the content.

## Tables

`UTable` defaults (`app.config.ts`) give the layout; pages don't restyle tables.

- No outer border and no tinted head. Heads are 12px medium muted, sentence case, 32px. Cells are `px-2.5 py-1` and
  `h-9.25`: 37px, the height of a row with a `⋯` button and its hairline (borders collapse into the row), so rows
  with and without one match. The first and last cells pad to the gutter, so the table lines up with the titles
  above it. Hairlines separate the head and each row.
- **Short columns only.** A table shows short fields; long content (rules, values, statements) is on the row's page or
  in the modal a row click opens.
- **Primary column:** the name alone, in `font-semibold text-highlighted`. People are a `UUser` with avatar and email;
  projects lead with their `tileAvatar`.
- **Cells never wrap**, names included: a table too wide for its section scrolls sideways inside the section's
  `scroll` body, and rows stay one line. Never add `whitespace-normal` or `flex-wrap` to a cell.
- **Scrolling:** a `scroll` section's body turns off the scrolling of a table directly inside it
  (`*:data-[slot=root]:overflow-visible`) and scrolls both ways itself, while the head row, sticky and solid by
  default, stays at its top. A table anywhere else scrolls itself, as Nuxt UI's does.
- **Optional fields get their own column.** Nothing a row may lack sits under another value: a description or a flag's
  schedule is a column of its own, with a muted `—` where it's missing. A description is one line,
  `max-w-xs truncate text-muted` with the full text in `title`, hidden on small screens.
- **Keys and IDs:** `CopyableKey`. **Actions and other machine values:** badges with `class="font-mono"`.
- **Numbers:** `font-mono tabular-nums`, right-aligned with `meta: { class: { th: 'text-end', td: 'text-end' } }`.
- **Dates:** `NuxtTime date-style="medium"` in `text-muted`; expiry is relative (`relative`).
- **Missing values:** a muted `—`. Write the word only when it means something ("Never" used, "Never" expires).
- **State:** a [state badge](#badges).
- **Row menu:** the last column, `{ id: 'actions', meta: { class: { td: 'text-end' } } }`, holding a `UDropdownMenu`
  with `:content="{ align: 'end' }"` around a `⋯` button. Add the column only when some row has an action, and give a
  row without actions no button.
- **Small screens:** hide secondary columns with `meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } }`.
- **Lists in a cell:** `BadgeSummary` shows two badges and an outline `+N` for the rest, on one line, with the rest in
  a tooltip and to screen readers; `mono` for machine values. The row click opens the whole list. Never let a list
  wrap or expand a row.
- **Row click:** `@select="(_, row) => navigateTo(...)"` opens the row's page. Without one it opens a modal: a details
  modal (API keys, members), or the edit form for those who may edit and a read-only view for the rest (roles,
  policies). A detail too long for a modal, with before and after and its own actions (Change requests, the flag
  page's History), opens in a `USlideover` from the right (`sm:max-w-2xl`, body `p-0`) that is open while the row's id
  is in the query, set and cleared with `router.replace`; its detail ends in an
  [action bar with notes](#sections). Buttons inside the row, such as copy, don't trigger it. A clickable row shows a
  pointer cursor and a hover tint (table defaults, from `data-selectable`), so never add either on a page.
- **Paged lists:** `ListMore` goes right under the table, inside the same section.
- **A table in a modal** (the account modal's API keys and Connected apps) sits in an
  `overflow-hidden rounded-md border border-default` box, keeps the table defaults, shows `:loading` with a `#loading`
  slot, and drops columns until it fits the modal.
- **Long lists** (the flags list, the audit logs, Change requests and Compare environments, which can reach thousands
  of rows) virtualize, so only the rows in view are in the DOM. Put a `ref` on the `scroll` section and give `UTable` a
  `virtualize` of `estimateSize: 37`, `getScrollElement: () => section.value?.scroller ?? null` and
  `initialRect: { width: 0, height: rows * 37 }`. The server has no element to measure, so without `initialRect` it
  renders no rows; with it, it renders every loaded row. Rows with a two-line `UUser` are 45px, so the audit logs and
  Change requests estimate 45.
- **Virtualized tables have fixed column widths.** The browser sizes columns to the rows in the DOM, so with only the
  rows in view they'd move while scrolling. Give `UTable` `:ui="{ base: 'w-full table-fixed', td: 'truncate' }"` and
  every column a width on its `th`, written out per column: `meta: { class: { th: 'w-48 max-sm:hidden', td:
  'max-sm:hidden' } }`. Widths include the cell padding and fit typical content; longer text ends in an ellipsis with
  the full text in `title`. A flex cell shrinks with `min-w-0` and truncates its text (`CopyableKey` and
  `BadgeSummary` already do; a `UUser` takes `:ui="{ root: 'min-w-0', wrapper: 'min-w-0', name: 'truncate',
  description: 'truncate' }"`). A panel wider than the widths spreads the extra across the columns; a narrower one
  scrolls the table sideways.
- **List toolbar** (the flags list): the section's `#header` holds the pickers and filters, each `w-full` on phones
  and a fixed `sm:` width, so they wrap onto their own lines there. A switch between views of the list, such as
  Active | Archived, is `UTabs` with `variant="pill" color="neutral" size="xs" :content="false"` in `#actions`.
  Filters live in the query, set with `router.replace`, and an empty state for no matches offers "Clear filters".
- **Selecting rows** (the flags list), only for those who can act on them: a first column of `UCheckbox`es through
  `v-model:row-selection` and `get-row-id`, the header box selecting the loaded rows. While rows are selected, a bar
  in the section's `#bar` slot, `flex flex-wrap items-center gap-2 border-y border-default bg-muted/40 px-4 py-2
  sm:px-6`, shows "N selected", outline action buttons and a ghost "Clear selection", and stays put while the rows
  scroll. The selection clears when the filters change and after the action succeeds.
- **A selection with a limit** (the server's, such as 100 flags) stops at it rather than erroring:
  `enableRowSelection` lets only selected rows through once it's full, so the other boxes disable, and the bar adds a
  muted `text-xs` "At most N at a time". The header box adds the first unselected loaded rows up to the limit,
  keeping those already picked, and clears the selection once it's full; its model is
  `getIsAllRowsSelected() || (getIsSomeRowsSelected() && 'indeterminate')`.

```vue
<PanelSection scroll>
  <UTable :data="rows" :columns="columns">
    <template #name-cell="{ row }">
      <span class="font-semibold text-highlighted">{{ row.original.name }}</span>
    </template>
    <template #description-cell="{ row }">
      <p v-if="row.original.description" :title="row.original.description" class="max-w-xs truncate text-muted">
        {{ row.original.description }}
      </p>
      <span v-else class="text-muted">—</span>
    </template>
    <template #key-cell="{ row }">
      <CopyableKey :value="row.original.key" />
    </template>
    <template #actions-cell="{ row }">
      <UDropdownMenu :items="rowActions(row.original)" :content="{ align: 'end' }">
        <UButton icon="i-lucide-ellipsis" :aria-label="`Actions for ${row.original.name}`"
                 color="neutral" variant="ghost" size="sm" />
      </UDropdownMenu>
    </template>
  </UTable>
  <ListMore :has-next-page="hasNextPage" :loading="isLoading" @load="loadNextPage()" />
</PanelSection>
```

## Badges

Badges default to neutral and subtle, 20px high with 12px medium text.

| Kind    | How                                                                          | Examples                |
|---------|------------------------------------------------------------------------------|-------------------------|
| Tag     | Default                                                                      | Roles, policies         |
| Kind    | `variant="outline"`                                                          | Flag type, "Built-in"   |
| Machine | `class="font-mono"`                                                          | Actions, API key scopes |
| State   | A `color` and the dot class below                                            | Expired, Verified       |
| Effect  | `success` + `i-lucide-plus`, or `error` + `i-lucide-minus`; `sr-only` effect | Policy statements       |

- State badges carry a dot, never an icon:
  `class="before:size-1.5 before:shrink-0 before:rounded-full before:bg-current"`. Use `error` for expired or failed,
  `warning` for pending or unverified, and `success` for verified or healthy.
- Built-in roles show their Title Case label through `roleLabel`, never the raw value.

## Buttons

Every page with the `dashboard` layout, and every modal opened from one, gives buttons `size: 'sm'` by default, as it
does inputs, input menus, tag inputs, date inputs, selects, select menus and textareas: `app.vue` wraps `UApp` in a
`UTheme` whose `props` set it while `route.meta.layout` is `dashboard`. Auth pages and the landing page keep their own
sizes.

| Role                | Props                                                                           |
|---------------------|---------------------------------------------------------------------------------|
| Page primary        | Default (solid primary), usually `icon="i-lucide-plus"`                         |
| Section action      | `color="neutral" variant="outline" size="sm"`                                   |
| Secondary (Cancel)  | `color="neutral" variant="subtle"`                                              |
| Navigation link     | `color="neutral" variant="link" size="sm" trailing-icon="i-lucide-arrow-right"` |
| Row menu            | `icon="i-lucide-ellipsis" color="neutral" variant="ghost" size="sm"`            |
| Icon button         | `color="neutral" variant="ghost"`                                               |
| Destructive trigger | `color="error" variant="subtle"`, with `i-lucide-trash` when it deletes         |
| Destructive confirm | Solid `error`, in `ConfirmModal`                                                |
| Weighty confirm     | Solid primary, in `ConfirmModal` with `confirmColor="primary"` (restore)        |

Buttons show `:loading` while their mutation runs.

## Key figures and read-only fields

A **stat strip** sits straight under the header band or tab bar:

```vue
<dl class="grid gap-px border-b border-default bg-border sm:grid-cols-3">
  <div class="bg-default px-4 py-3.5 sm:px-6">
    <dt class="text-xs font-medium text-muted">Environments</dt>
    <dd class="mt-1 font-mono text-lg font-semibold text-highlighted tabular-nums">3</dd>
  </div>
</dl>
```

- Use it for a fixed number of cells; a variable number leaves a grey block in a half-filled last row.
- Numbers are mono; words and dates are sans at the same size. A missing value is `—`.

**Read-only fields** show facts about one thing, such as the account modal's profile or a details modal. They look
like form fields without the input: the label above, the value 4px below, 16px between fields, and no hairlines. Short
facts sit two to a row from `sm`; a list or a long value spans both columns.

```vue
<dl class="grid gap-4 text-sm sm:grid-cols-2">
  <div>
    <dt class="font-medium text-default">Member since</dt>
    <dd class="mt-1 text-highlighted">November 2026</dd>
  </div>
  <div class="sm:col-span-2">
    <dt class="font-medium text-default">Roles</dt>
    <dd class="mt-1 flex flex-wrap gap-1"><UBadge label="Editor" /></dd>
  </div>
</dl>
```

- Never put a label beside its value in a view. Forms are the exception, for a read-only value among inputs (see
  [Forms and modals](#forms-and-modals)).
- A grouped list labels each group with a 12px muted caption, as the forms that edit it do (an API key's actions by
  resource).

## Empty, loading and coming-soon states

- **Empty:** every list has a `UEmpty` that says what's missing and offers the action, or says who has to act. The
  defaults fill the rest of the panel (`flex-1`) on the raised surface, with the content 64px from the top: a 13px
  title in an outlined box, then a muted description. No icon. Actions are `variant: 'link'` with no icon, the first
  in primary and any other `color: 'neutral'`. Inside a section it sits under the section header, and the section
  takes `fill` while it shows one, so the empty state reaches the bottom of the page.
- **Waiting:** `BeaconPulse` in the `#leading` slot, for "Joining the project".
- **Failed load:** a `UEmpty` or `UAlert` with the server's message and a "Try again" action.
- **Loading:** the bar at the top of the window shows page loads; a table passes `:loading` with a `#loading` slot;
  buttons spin while their mutation runs.
- **Coming soon:** a `border border-dashed border-accented` panel with an outline "Coming soon" badge.

## Forms and modals

- Fields are `UFormField` with 13px labels and 12px descriptions, hints, help and errors; inputs take
  `class="w-full"`. Optional fields show `hint="Optional"`.
- **Code inputs**, which hold keys, paths, rules, JSON or other machine values, use `:ui="{ base: 'font-mono' }"` and
  `spellcheck="false"`, so the browser doesn't underline them. Nuxt UI passes it to the input element, and no theme
  default can set an attribute, so each code input sets it.
- **Read-only values in a form**, such as a key or the roles using a policy, are a `UFormField` with
  `orientation="horizontal"`: the label on the left and the value at the end of the row, so they don't read as inputs.
- **Pickers with a limit** stop at it instead of showing an error, and the field's `help` states it ("Up to 20 …"):
  `UCheckboxGroup` and `UInputTags` take `:max`; a `multiple` `UInputMenu` disables its unchosen items and turns
  `create-item` off once full. The limit is a constant in `shared/utils/projects.ts` that the schema uses too.
- **Validation:** a field shows its error on blur or submit. After a failed submit, `@error` sets `submitted`, which
  turns on `eagerValidation` so errors clear as the user types. Without it, the stale error would clear only when the
  submit click blurs the field, moving the button before the click lands.
- **Read-only:** a form the user can't change stays visible but `disabled`, with a muted lock note
  (`i-lucide-lock`) where the submit button would be.
- **Modals:** 20px padding with hairlines between header, body and footer. The form sits in the body with an `id`;
  the footer holds Cancel and the submit button linked by `form="…"`, end-aligned, so Enter still submits. A modal
  that shows a secret closes only from its "Done" button.
- **Settings modals** (`ProjectSettingsModal`, `OrganizationSettingsModal`, `AccountModal`) open from a menu or the
  sidebar and live in the query (`?settings=`, `?account=`), set with `router.replace`, so they open over any page and
  survive a reload. The body stacks groups with `gap-7` and a `USeparator` between them. Each group has an
  `h3.text-sm.font-semibold.text-highlighted` title, one muted sentence, and its form (`flex flex-col gap-4`) with its
  own submit button right-aligned at its end, so there's no footer. A danger row comes last: an
  `h3.text-sm.font-semibold.text-error` naming the action, one muted sentence on its consequence, and the error subtle
  button on the right, in `flex flex-wrap items-center justify-between gap-4`. Opening resets the forms to the saved
  values. With several sections, a list on the left picks one, as the account modal does.
- **Details modals** show a row in full, read-only: the object's name as the title, then
  [read-only fields](#key-figures-and-read-only-fields), long lists last and full width. The footer holds a solid
  "Close" and, for those who may edit, outline buttons that close it and open the edit form.
- **Confirmations** go through `ConfirmModal`: the title is a question naming the object ("Delete Staging?"), the
  confirm button repeats the verb ("Delete environment"), and with `confirmText` the user types a value first. Its
  default slot fills the body, such as the flags an attribute's deletion affects; a component wrapping it is opened
  with `useOverlay`, which passes props but not slots. A change that matters but can be undone, such as restoring a
  flag version, confirms with `confirmColor="primary"` instead of the red button. An action the server would refuse
  sets `confirmDisabled` and says why in the description, such as deleting a segment that flags still use.
- **A confirmation with its own form or data**, such as deleting the account (`AccountDeletionModal.vue`), which lists
  what goes with it and asks for a TOTP code, is its own modal laid out like `ConfirmModal`: the question as the title,
  the typed value labelled "Type … to confirm" in mono, the form fields after it, and the solid error button in the
  footer, disabled until the typed value matches.

## Shell and navigation

- The top bar (`h-12`) and the sidebar (`14rem`, a 48px rail when collapsed) are raised, with hairlines between them
  and the panel. The logo block in the top bar is as wide as the open sidebar.
- Below `lg` the sidebar is a slideover. Its `h-12` header holds the logo on the left and the close button on the
  right, and the organization switcher sits above the sections with no hairline. The top bar then shows only the menu
  button and the project switcher on the left, so the project's name has room.
- A page whose data others change while it's open (the audit logs) sets `refreshKey` in `definePageMeta`; the top bar
  then shows a ghost `i-lucide-refresh-cw` icon button before the theme button, spinning while it refetches.
- Navigation rows are 30px with 16px icons; the active item is `font-medium text-highlighted` on `bg-selected`, with
  a 2px amber bar.
  Groups have muted labels, and the rail shows a divider between groups.
- Menus use 16px icons and muted 12px group labels; a switcher item's description holds the user's role.

## Auth pages

Login, sign-up, forgot and reset password and email verification use `app/layouts/auth.vue`. So does the OAuth
consent page (`oauth/authorize.vue`), which is signed in:

- **Layout:** a page of its own with no landing header or footer. The dot grid fills the canvas, with the logo above a
  400px column.
- **Card:** each page renders a raised `UPageCard` (24px padding, 32px from `sm`) around its `UAuthForm`, whose
  defaults left-align a 20px title and 13px description.
- **A card without a form**, such as the consent page, writes the same header itself: an
  `h1.text-xl.font-semibold.tracking-tight.text-highlighted`, then a `p.mt-1.5.text-sm.text-muted`. Its facts are
  [read-only fields](#key-figures-and-read-only-fields), and its choices are full-width `lg` buttons, the primary one
  first and the other `neutral` `subtle`.
- **Controls:** fields, the submit button and the Google button (`authProviders`) use `size: 'lg'`.

## Motion

The landing keyframes in `main.css`, such as `animate-beacon-radiate`, are the only animations besides Nuxt UI's own.
Anything that moves on its own carries `motion-reduce:hidden`.

## Copy

- Sentence case everywhere, with contractions.
- "New X" opens a form, "Create X" submits it, "Save changes" saves an edit.
- Built-in roles are shown in Title Case through `roleLabel` ("Owner"); custom roles keep their name. Organization
  roles go through `organizationRoleLabel` ("Admin").
- Toasts are past tense and name the object: "Project created", "Invitation resent", "You joined Checkout".
- Dates are absolute ("Oct 23, 2026"), except expiry, which is relative ("in 7 days").
- Descriptions are one sentence that says what the thing is for, not how to use the screen.

## Building blocks

| File                               | Use                                                                           |
|------------------------------------|-------------------------------------------------------------------------------|
| `app/components/PanelSection.vue`  | The raised [section](#sections) every page body is built from                 |
| `app/components/CopyableKey.vue`   | Mono key with a copy button; `block` fills the width                          |
| `app/components/ListMore.vue`      | Loads the next page of an infinite list when it scrolls into view             |
| `app/components/BeaconPulse.vue`   | The beacon mark with radiating rings, for waiting states                      |
| `app/components/ConfirmModal.vue`  | Confirms an action; `confirmText` asks for a typed value; `confirmDisabled`   |
| `app/components/BadgeSummary.vue`  | A list of badges in a table cell: two, then `+N` with the rest in a tooltip   |
| `app/components/DateTimeInput.vue` | Date and time input with a calendar and a clear button; `v-model` is ISO 8601 |
| `app/utils/avatar.ts`              | `tileAvatar`, the initials tile for a project or organization                 |

## Component defaults

`app/app.config.ts` sets these for the signed-in app and the auth pages:

| Component                           | Default                                                                                                                                            |
|-------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------|
| `accordion`                         | Rows and bodies at the gutter, square rows with the table's hover tint, a 16px chevron                                                             |
| `badge`                             | Neutral and subtle; 20px with 12px text                                                                                                            |
| `button`, `input`, `inputMenu`      | 16px icons at the default size                                                                                                                     |
| `select`, `selectMenu`              | 16px icons at the default size                                                                                                                     |
| `input`, `inputMenu`, `inputTags`   | `sm`: 12px text at every width (`text-xs`), so 28px tall                                                                                           |
| `inputDate`, `select`, `selectMenu` | `sm`: 12px text at every width (`text-xs`)                                                                                                         |
| `textarea`                          | `sm`: 12px text at every width (`text-xs`)                                                                                                         |
| `tabs`                              | 16px icons; `link`: raised bar, 2px indicator, no gap; the tab fills the body and shrinks to it, so a scroll section inside keeps the bar in place |
| `tabs` `pill`                       | No slide or color fade, so the label turns white in the same frame the pill moves under it, even while the page is busy                            |
| `tabs` `pill` at `xs`               | 2px list padding, so a view switch is 28px like the controls beside it                                                                             |
| `formField`                         | 12px descriptions, hints, help and errors                                                                                                          |
| `dropdownMenu`                      | 16px icons, muted 12px labels                                                                                                                      |
| `table`                             | No box or tint; 12px heads, 37px rows, gutter edges, pointer on clickable rows; a sticky, solid head row                                           |
| `empty`                             | Fills the panel, raised, top-aligned, 13px title in an outlined box                                                                                |
| `pageCard`                          | 24px padding, 32px from `sm`; 13px title and description (auth cards)                                                                              |
| `dashboardSidebar`                  | Raised, a 48px rail; sits below the top bar                                                                                                        |
| `dashboardPanel`                    | Sits below the top bar; the body is the canvas, with no padding or gap                                                                             |
| `navigationMenu`                    | Vertical: 30px rows, 16px icons, active row tinted with a bar; rail dividers                                                                       |
| `modal`                             | 20px padding, footer buttons aligned to the end                                                                                                    |
| `pageHeader`                        | Raised band: inline title · description, actions at the end                                                                                        |
| `authForm`                          | Left-aligned 20px title and 13px description                                                                                                       |

`app/app.vue` adds defaults for signed-in pages only, through `UTheme`: `button`, `input`, `inputMenu`, `inputTags`,
`inputDate`, `select`, `selectMenu` and `textarea` are `sm`.

## Changing the system

- **Change the default, not the page.** A look that should apply everywhere goes in `app.config.ts` or `main.css`.
  When a Nuxt UI default has a responsive class, such as `sm:p-6`, the override restates it (`sm:p-5`), because
  tailwind-merge only replaces classes with the same breakpoint. Check the default in `.nuxt/ui/<component>.ts`.
- **No custom utility classes.** Repeated patterns are inline Tailwind, or a shared component at the root of
  `app/components/` once a layout repeats across pages, as `PanelSection` does.
- **Keep this skill true.** A change to a token, default, building block or rule updates this file in the same change;
  `readme-sync` checks it.
- **Look at it.** Run the `e2e` skill and check the change at every viewport in its Viewports table, `xs` to `xl`, in
  light and dark mode.

## Checklist

- The page renders its own panel, with a `UPageHeader` band and `PanelSection` slabs on the canvas.
- Titles, the first table column and form fields share the gutter.
- Content fills the panel at every width, including 2560px: no `max-w-*` on page content, and side-by-side columns
  split by ratio.
- Tables use the defaults: short columns, names semibold and alone, optional fields in their own column, lists in a
  `BadgeSummary`, keys in `CopyableKey`, numbers mono and right-aligned, `—` for missing values, a `⋯` row menu only
  where a row has actions.
- Settings are in a modal, never a page.
- One primary button per page; section actions are small outline buttons.
- Every list has an empty state that offers the next step or says who can take it.
- `font-mono` only on machine values; captions are 12px `font-sans`.
- Amber appears only on the primary action, the active item, focus and selection.
- Light and dark mode, desktop and phone, all checked.

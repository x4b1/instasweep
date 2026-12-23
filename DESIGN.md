---
name: Cleanup
description: "The account as a map: one colour per list, removing shrinks it."
colors:
  ink: "#111111"
  ground: "#ffffff"
  sidebar: "#fafafa"
  danger: "#b91c1c"
  danger-hover: "#991b1b"
  danger-tint: "#fef2f2"
  muted: "#f5f5f5"
  muted-text: "#575757"
  line: "#e5e5e5"
  control-line: "#8a8a8a"
  likes: "#ff5a36"
  stories: "#7b3ff2"
  saved: "#ffc21c"
  posts: "#2563eb"
  chats: "#c81d68"
  tagged: "#08758c"
  groups: "#4b5563"
  highlights: "#111827"
  follows: "#4d7c0f"
typography:
  body:
    fontFamily: "Geist Variable, sans-serif"
    fontSize: "15px"
  title:
    fontFamily: "Geist Variable, sans-serif"
    fontSize: "1.4rem"
    fontWeight: 900
    letterSpacing: "-0.035em"
  number:
    fontFamily: "Geist Variable, sans-serif"
    fontSize: "6rem"
    fontWeight: 900
    lineHeight: 1.05
    letterSpacing: "-0.035em"
    fontFeature: "tnum"
  headline:
    fontFamily: "Geist Variable, sans-serif"
    fontSize: "2.5rem"
    fontWeight: 900
    letterSpacing: "-0.035em"
rounded:
  control: "0.625rem"
  block: "0.875rem"
spacing:
  xs: "4px"
  sm: "8px"
  md: "16px"
  lg: "32px"
components:
  button-primary:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.ground}"
    rounded: "{rounded.control}"
    height: "36px"
    padding: "0 10px"
  button-danger:
    backgroundColor: "{colors.danger}"
    textColor: "{colors.ground}"
    rounded: "{rounded.control}"
    height: "36px"
  button-danger-hover:
    backgroundColor: "{colors.danger-hover}"
  input:
    backgroundColor: "{colors.ground}"
    textColor: "{colors.ink}"
    rounded: "{rounded.control}"
    height: "32px"
    padding: "4px 10px"
  action-planned:
    backgroundColor: "{colors.danger-tint}"
    textColor: "{colors.danger-hover}"
---

# Cleanup

## Overview

The account is a map: one block per list, sized by how much is in it. Removing shrinks the map.
White work area, quiet sidebar, one saturated colour per list, very heavy numbers. Light only.

## Colors

- **One List, One Colour.** A list keeps its colour on its block, sidebar dot and page header. It is set once, by `data-list` in `web/src/styles.css`.
- **The Red Means Removal Rule.** Red appears only where something will be or is being removed, or has failed.
- Actions that are not destructive are ink, never a list colour.

## Typography

Geist, self-hosted. Weight 900 for headlines and block numbers.

- **Headline** (900, 2.5rem, 2rem on phones): page titles.
- **Title** (900, 1.4rem): the slim header.
- **Number** (900, scales with its block up to 6rem, tabular): block counts.
- **Body** (15px): everything else. Numbers in tables are tabular.

## Layout

A 224px sticky sidebar and one fluid work area with 32px padding. The map fills the remaining height. Lists are a pinned toolbar, the content, and an action bar pinned to the bottom. Below 720px the sidebar becomes a top bar, the map becomes a column of 112px blocks, the padding is 16px and touch targets are at least 44px.

## Elevation & Depth

Flat. Surfaces are separated by 1px lines and tonal fills, not shadows. Only dialogs sit above the page.

## Shapes

Rounded rectangles: controls 0.625rem, blocks and headers 0.875rem. Profile pictures are circles. Sidebar dots are small rounded squares.

## Components

shadcn/ui (Base UI) in `web/src/components/ui`. Use these for every control.

- **Map** (`Overview.tsx`, `treemap.ts`): small and unread lists get a minimum size. Unread shows "?" and says so; partly read shows "+".
- **Page header**: a panel in the list's colour. `slim` on pages that are mostly list.
- **People table** (`Follows.tsx`): one row per account with one action. Ticks only select rows for bulk setting. A planned action turns its control red. The table is one tab stop. Kept accounts are hidden unless asked for. Rows load as you scroll.
- **Action bar**: what is planned or ticked, and one button that names the removal. Each list removes its own; there is no run across lists.
- **Run panel**: progress and Stop, on every page while a run is on. The running block pulses and throws off pieces.
- **Confirm**: AlertDialog listing what is included; Cancel takes focus.

## Motion

View Transitions grow a block into its page header and close the gap a removal leaves. Reduced motion turns this off.

## Do's and Don'ts

- Do show the list and confirm before removing anything.
- Do say when a list was read and offer Refresh.
- Don't invent a size for a list that has not been read, or read it just to draw the map.

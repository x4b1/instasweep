---
version: 1
slug: "web-src-app-tsx"
primary_target: "web/src/App.tsx"
related_targets: []
---

# Cleanup backoffice

Mode: Operate. One owner, local, desktop first. Job: see how much of you is on Instagram, pick what goes, watch it shrink.
Scope: Map (was Overview), People (follows and followers), Chats, Group chats, Posts, Story archive, Highlights, Tagged photos, Likes, Saved, Privacy. Same Go API and features. No footprint history.
Constraints: preview before delete, local only, WCAG AA, reduced motion, cached lists with Refresh, never auto-read lists from Instagram for the map, no resume after restart.

## Direction contract

- THESIS: The account is a map of blocks sized by how much is there; it refuses the grey stat-card dashboard.
- OWN-WORLD: shadcn/ui on white, quiet #fafafa sidebar, ink #111, one saturated colour per list, Geist with very heavy large numbers; red only for deletion and errors.
- STORY: Sees the size of each list, opens a block, ticks, confirms on that page, watches the block shrink.
- FIRST VIEWPORT: 224px sidebar; "N traces" headline, Refresh at top right; full-height treemap below.
- FORM: disk-usage treemap, impeccable's pick in re-roll 1; seed:18a3680c3d29a01f.
- FINISH: "unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance"

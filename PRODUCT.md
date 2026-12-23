# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

One person, the owner, running it on their own machine to clean up their own accounts. Comfortable with a terminal.

## Product Purpose

A personal backoffice for account cleanup: see what is there, choose what to remove, remove it. The aim is both a tidier account and a smaller footprint. Success is less data exposed without losing anything meant to be kept.

## Operating Context

- Started from a terminal and used in a local browser.
- Instagram sign-in happens in a Chrome window the app opens; the app keeps the `sessionid` cookie.
- Deletion runs take hours, run in the background and log to the terminal.
- A copy of the account data has already been downloaded from Instagram.

## Capabilities and Constraints

- Built: followers/following comparison; deleting chats from the owner's side; unfollowing accounts that do not follow back; planning one action per account (unfollow, remove follower, both, or keep); archiving or deleting posts; removing followers, likes, saved posts, photo tags, highlights and archived stories; leaving group chats; disconnecting synced contacts; making the account private.
- Removals run only on ticked items, as a slow background queue that stops at the first error. One queue at a time. Ticks survive a restart; the queue does not.
- Chat cleanup lists all one-to-one chats and message requests, with a filter by age of the last message. Groups have their own list.
- Uses Instagram's private API: accounts can be restricted, and endpoints can change. No removal or privacy change is yet confirmed to work on the real account.
- Not built: comments, search history and close friends (no known way to list or clear them), unsending messages.
- Open decision: which services beyond Instagram the backoffice will cover.

## Brand Commitments

Block map: each list is a colour block sized by how much is there, on shadcn/ui. Chosen on 2026-12-26, replacing an earlier conventional admin dashboard.

## Product Principles

1. Preview before delete: nothing is removed without the list being shown and confirmed.
2. Everything stays local: no hosted service; session and data never leave the machine except to the service being cleaned.

## Accessibility & Inclusion

WCAG AA basics: readable contrast, keyboard use, labelled controls.

# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Parents who follow one or more children's growth and development together. They use phones and laptops about equally: they record quickly on a phone (after a posyandu or doctor visit, or at home) and review charts and history on a larger screen. Two parents have separate accounts and share the same family records.

## Product Purpose

zegrow lets parents record and follow a child's growth (weight, length or height, head circumference) and developmental milestones in one shared place. Success means parents keep these records over time and come back to them as a warm record of the child's journey. The product is not only a medical log.

## Positioning

The feeling it aims for is a growth keepsake ("kenangan tumbuh"): the journey of a child growing up, kept by both parents together. The records sit on the WHO growth reference, but it should not read as a clinical form or a paper KIA/KMS book.

## Operating Context

- **Families:** a family has an owner and members who join through an invitation link. One account can belong to several families, and a family can have several child profiles.
- **Measurements:** each entry has a date and any of weight (kg), length/height (cm) and head circumference (cm). It is plotted against the WHO curves in `frontend/public/who-curves.json`.
- **Milestones:** 18 developmental milestones across age bands from 0 to 24 months. Each is marked seen, not seen, or not yet observed.
- **Settings:** the dashboard shows dates in the application time zone from `GET /api/growth/settings`.

## Capabilities and Constraints

- **Stack:** a Next.js app (`frontend/`) that proxies `/api/*` to the Go backend. The flows are register and login, create and join a family, add a child, record and correct measurements, view the growth chart, and track milestones.
- **Language:** all interface copy stays in Bahasa Indonesia.
- **Admin access:** admins can read every family's data through `?scope=all` (the API only). There is no admin UI yet.

## Brand Commitments

The name is "zegrow", always written in lowercase (owner decision). The mark is a round yellow chick face: alone in the brand lockup, and on an ink rounded square as the favicon (`frontend/src/app/icon.svg`). The visual system lives in `DESIGN.md`.

## Evidence on Hand

- The WHO growth reference data in `frontend/public/who-curves.json`.
- There are no testimonials, user counts, clinical endorsements or partner logos. Do not invent any.

## Product Principles

- **A keepsake, not a form.** Recording should feel like adding to the child's story, while the data stays precise.
- **Shared by both parents.** Either parent can record, and both see the same truth.
- **Quick to record, calm to review.** Recording is fast on a phone; reviewing is unhurried on a larger screen.
- **Understandable at a glance.** Growth against the WHO curves should be clear without medical knowledge.

## Accessibility & Inclusion

The interface must be readable for every age of caregiver: high contrast, comfortable text sizes, and clear touch targets on phones.

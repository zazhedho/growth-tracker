# IDAI 2027 seed check

Compare these PostgreSQL rows with the [approved catalog](catalog-idai.md). Both window ends are exclusive. `late_after` is measured from the due date, and `max_age` is measured from birth. `NULL` marks an unstated cutoff or timing.

| Vaccine | Series | Dose | Timing | `late_after` | `max_age` |
|---|---|---|---|---|---|
| hb | default | 0. HB-0 | age 0 day | 1 day | 1 month |
| hb | default | 1. HB-1 | age 2 month | 1 month | 18 year |
| hb | default | 2. HB-2 | age 3 month | 1 month | 18 year |
| hb | default | 3. HB-3 | age 4 month | 1 month | 18 year |
| hb | default | 4. HB-4 (booster) | age 18 month | 6 month | 18 year |
| hb | dtpa-2-4-6 | 0. HB-0 | age 0 day | 1 day | 1 month |
| hb | dtpa-2-4-6 | 1. HB-1 | age 2 month | 1 month | 18 year |
| hb | dtpa-2-4-6 | 2. HB-2 | age 4 month | 1 month | 18 year |
| hb | dtpa-2-4-6 | 3. HB-3 | age 6 month | 1 month | 18 year |
| hb | dtpa-2-4-6 | 4. HB-4 (booster) | age 18 month | 6 month | 18 year |
| polio-opv | default | 0. OPV-0 | age 0 day | 2 month | 2 month |
| polio-opv | default | 1. OPV-1 | age 2 month | 1 month | 18 year |
| polio-opv | default | 2. OPV-2 | age 3 month | 1 month | 18 year |
| polio-opv | default | 3. OPV-3 | age 4 month | 1 month | 18 year |
| polio-opv | default | 4. OPV-4 (booster) | age 18 month | 6 month | 18 year |
| ipv | default | 1. IPV-1 | age 4 month | 1 month | NULL |
| ipv | default | 2. IPV-2 | age 9 month | 3 month | NULL |
| ipv | dtpa-2-4-6 | 1. IPV-1 | age 2 month | 1 month | NULL |
| ipv | dtpa-2-4-6 | 2. IPV-2 | age 4 month | 1 month | NULL |
| ipv | dtpa-2-4-6 | 3. IPV-3 | age 6 month | 1 month | NULL |
| ipv | dtpa-2-4-6 | 4. IPV-4 (booster) | age 18 month | NULL | NULL |
| bcg | default | 1. BCG | age 0 day | 1 month | 15 month |
| dtp | default | 1. DTP-1 | age 2 month | 1 month | 5 year |
| dtp | default | 2. DTP-2 | age 3 month | 1 month | 5 year |
| dtp | default | 3. DTP-3 | age 4 month | 1 month | 5 year |
| dtp | default | 4. DTP-4 (booster) | age 18 month | 6 month | 5 year |
| dtp | default | 5. DTP-5 (booster) | age 5 year | 3 year | 10 year |
| dtp | default | 6. Td/Tdap (booster) | age 10 year | 9 year | NULL |
| dtp | dtpa-2-4-6 | 1. DTP-1 | age 2 month | 1 month | 5 year |
| dtp | dtpa-2-4-6 | 2. DTP-2 | age 4 month | 1 month | 5 year |
| dtp | dtpa-2-4-6 | 3. DTP-3 | age 6 month | 1 month | 5 year |
| dtp | dtpa-2-4-6 | 4. DTP-4 (booster) | age 18 month | 6 month | 5 year |
| dtp | dtpa-2-4-6 | 5. DTP-5 (booster) | age 5 year | 3 year | 10 year |
| dtp | dtpa-2-4-6 | 6. Td/Tdap (booster) | age 10 year | 9 year | NULL |
| hib | default | 1. Hib-1 | age 2 month | 1 month | 6 year |
| hib | default | 2. Hib-2 | age 3 month | 1 month | 6 year |
| hib | default | 3. Hib-3 | age 4 month | 1 month | 6 year |
| hib | default | 4. Hib-4 (booster) | age 18 month | 6 month | 6 year |
| hib | dtpa-2-4-6 | 1. Hib-1 | age 2 month | 1 month | 6 year |
| hib | dtpa-2-4-6 | 2. Hib-2 | age 4 month | 1 month | 6 year |
| hib | dtpa-2-4-6 | 3. Hib-3 | age 6 month | 1 month | 6 year |
| hib | dtpa-2-4-6 | 4. Hib-4 (booster) | age 18 month | 6 month | 6 year |
| pcv | idai-3p1 | 1. PCV-1 | age 2 month | 1 month | 6 year |
| pcv | idai-3p1 | 2. PCV-2 | age 4 month | 1 month | 6 year |
| pcv | idai-3p1 | 3. PCV-3 | age 6 month | 3 month | 6 year |
| pcv | idai-3p1 | 4. PCV-4 (booster) | age 12 month | 6 month | 6 year |
| pcv | program-2p1 | 1. PCV-1 | age 2 month | 1 month | 6 year |
| pcv | program-2p1 | 2. PCV-2 | age 3 month | 1 month | 6 year |
| pcv | program-2p1 | 3. PCV-3 (booster) | age 12 month | 3 month | 6 year |
| rotavirus | rv1 | 1. RV-1 | age 6 week | 7 week | 13 week |
| rotavirus | rv1 | 2. RV-2 | 4 week after dose 1 | NULL | 24 week |
| rotavirus | rv5 | 1. RV-1 | age 6 week | 7 week | 13 week |
| rotavirus | rv5 | 2. RV-2 | 4 week after dose 1 | 6 week | NULL |
| rotavirus | rv5 | 3. RV-3 | 4 week after dose 2 | 6 week | 32 week |
| rotavirus | program | 1. RV-1 | age 2 month | 1 month | NULL |
| rotavirus | program | 2. RV-2 | age 3 month | 1 month | NULL |
| rotavirus | program | 3. RV-3 | age 4 month | 1 month | 7 month |
| influenza | default | 1. Flu-1 | age 6 month | NULL | NULL |
| influenza | default | 2. Flu-2 | 4 week after dose 1 | NULL | NULL |
| influenza | default | 3. Yearly | every 1 year after dose 2 or latest repeat | NULL | NULL |
| influenza | 9-plus | 1. Flu-1 | age 9 year | NULL | NULL |
| influenza | 9-plus | 3. Yearly | every 1 year after dose 1 or latest repeat | NULL | NULL |
| mr-mmr | default | 1. MR-1 | age 9 month | 3 month | 18 year |
| mr-mmr | default | 2. MR-2 (booster) | age 15 month | 9 month | 18 year |
| mr-mmr | default | 3. MR-3 (booster) | age 5 year | 3 year | 18 year |
| je | default | 1. JE-1 | age 9 month | 3 month | 18 year |
| je | default | 2. JE-2 (booster) | 1 year after dose 1 | 1 year | 18 year |
| varicella | msd | 1. V-1 | age 12 month | 12 month | 18 year |
| varicella | msd | 2. V-2 | 3 month after dose 1 | NULL | NULL |
| varicella | bf | 1. V-1 | age 12 month | 12 month | 18 year |
| varicella | sinovax | 1. V-1 | age 12 month | NULL | NULL |
| varicella | sinovax | 2. V-2 | NULL | NULL | NULL |
| hepa | default | 1. HepA-1 | age 12 month | 735 day | 18 year |
| hepa | default | 2. HepA-2 | 6 month after dose 1 | NULL | 18 year |
| typhoid | polysaccharide | 1. Ty-1 | age 2 year | 1 year | 5 year |
| typhoid | polysaccharide | 2. Ty (repeat) | every 3 year after dose 1 or latest repeat | NULL | NULL |
| typhoid | tcv | 1. Ty-1 | age 2 year | NULL | NULL |
| dengue | default | 1. DEN-1 | age 4 year | 15 year | NULL |
| dengue | default | 2. DEN-2 | 3 month after dose 1 | NULL | NULL |
| hpv | 2-dose | 1. HPV-1 | age 9 year | NULL | NULL |
| hpv | 2-dose | 2. HPV-2 | 6 month after dose 1 | 6 month | NULL |
| hpv | 3-dose-bivalent | 1. HPV-1 | age 15 year | NULL | NULL |
| hpv | 3-dose-bivalent | 2. HPV-2 | 1 month after dose 1 | NULL | NULL |
| hpv | 3-dose-bivalent | 3. HPV-3 | 6 month after dose 1 | NULL | NULL |
| hpv | 3-dose-quadri-nona | 1. HPV-1 | age 15 year | NULL | NULL |
| hpv | 3-dose-quadri-nona | 2. HPV-2 | 2 month after dose 1 | NULL | NULL |
| hpv | 3-dose-quadri-nona | 3. HPV-3 | 6 month after dose 1 | NULL | NULL |

## Catalog details

- HepA-1 ends at age 3 years, 735 days after its due age of 12 months using A1. Both original ages are in the dose note.
- Influenza splits at age 9 when the first dose is given. Yearly repeats start from the last dose of the initial course for the selected series. The polysaccharide typhoid repeat starts from Ty-1.
- HB-0 exceptions, the DTP minimum age, BCG tuberculin testing, PCV late-start and high-risk rules, and MR/MMR late-start rules are dose notes.
- MSD V-2 uses the 3-month interval for ages 1–12. The 4–8-week interval from age 13 is in the note. Sinovax V-2 has `NULL` timing because the catalog gives no interval for that optional dose.
- TCV’s repeat at age 5 applies only when the first dose was given before age 2. It is a dose note.
- The two HPV series for first doses from age 15 share the same age range. Product distinguishes them. Their intervals are measured from HPV-1.
- The A4 IPV booster has a due age of 18 months. The catalog gives no optimal end or catch-up limit for it.

# Development roadmap

GitHub issues are the source of truth for status and scope. This file records the order and the coverage audit.

## Order

1. **Foundations:** #3 (Docker) unblocks every database issue, then #5, #7–#13. Without Docker, #6, #21, #44, #45 and
   #66–#69 can proceed, because none needs a database.
2. **Players and builds:** #15–#25, with the interface in #26–#28. The shared frontend (#66–#68) comes first.
3. **Game ingestion:** #29–#43.
4. **Analytics:** #44–#53.
5. **Lineups and defence:** #54–#65.
6. **Dashboard pages and optimiser:** #69–#88.
7. **Quality:** #89–#96. Tests are part of every issue; this phase adds cross-cutting checks.

The critical path is identity, builds, ingestion schema, worker, game extraction, matching, draft, confirmation,
corrections, snapshots and then every statistic:
#3 → #5 → #7 → #9 → #10 → #20 → #22 → #29 → #30 → #32 → #33 → #34 → #35 → #36 → #39 → #46.

## Specification coverage

| Specification | Issues |
|---|---|
| 1–3 Scope, repository, stack, local tooling | #1, #2, #3, #4 |
| 4 Architecture and boundaries | #1, #6, #21, #67 |
| 5 Users, squads, memberships, players, gamertags | #7, #15, #16, #17 |
| 5 Builds and flexible attributes | #9, #18, #19 |
| 5 Games, participants, statistics | #11, #36 |
| 5 Lineups and analytics aggregates | #13, #46, #54 |
| 5 Assignments, screenshots, extractions, audit | #8, #10, #12 |
| 6 Gamertag-only identity; human choice when ambiguous | #17, #32, #33, #42 |
| 6 Build position separate from position played | #11, #33, #50 |
| 6 Unverified data never confirmed; originals kept | #10, #20, #25, #34, #36 |
| 6 No duplicates; missing is not zero | #11, #30, #35, #44, #68 |
| 6 Corrections and recalculation | #39, #40, #46, #76, #90, #91 |
| 6 Sample sizes and misleading rankings | #45, #53, #68, #82 |
| 7 Player and build management, build screenshots | #15–#28 |
| 8 Provider abstraction, background extraction, retry | #21, #22, #23, #37 |
| 8 Game and box-score extraction, validation | #29, #30, #31, #43 |
| 8 Matching, suggestions, review, confirmation | #32–#36, #41, #42 |
| 9 Individual analytics | #44, #47, #48, #50, #53 |
| 9 Build analytics | #49, #50, #60 |
| 9 Squad analytics and trends | #51, #52 |
| 9 Four-player lineups | #54, #55, #56, #61 |
| 9 Pairs, trios, build and position combinations, teammates | #57, #58, #59, #60 |
| 10 Defensive assignments and matchup analysis | #62, #63, #64, #65, #80 |
| 11 Optimiser scoring, weights, evidence, explanation | #81–#88 |
| 12 Design system, shell, components, charts, accessibility | #66, #67, #68, #69, #93 |
| 12 Squad overview | #70 |
| 12 Players and comparisons | #26, #71, #72 |
| 12 Builds | #27, #28, #73 |
| 12 Game history and details | #74, #75, #76 |
| 12 Lineups | #77, #78 |
| 12 Defensive analysis | #79, #80 |
| 12 Screenshot ingestion | #28, #41, #42 |
| 12 Lineup optimiser | #88 |
| 13 API standards, logging, transactions, indexes | #6, #36, #38, #92 |
| 14 Testing | Every issue, plus #5, #14, #43, #89, #90, #91, #95 |
| 15 Documentation and `CLAUDE.md` | #1, #96 |
| 16–20 Backlog and working method | `CLAUDE.md`, #4 |
| Several squads and editions | #7, #15, #95 |
| Backup of local data (added; not in the specification) | #94 |

## Known risks

| Risk | Handling |
|---|---|
| Migrations and Compose have not run | #3 comes first |
| Real NBA 2K27 screen layouts have not been seen | #9, #23 and #43 need real screenshots from the owner |
| Extraction accuracy and cost are unknown | Every value is reviewed; #23 and #43 measure both |
| Five-position lineups with many builds spread games thinly | Pairs and trios (#57, #58); evidence rules (#82) |
| Reliability limits are judgement, not derived | Constants in one place (#45) |

## Backlog

### Architecture and Project Foundations

| Issue | Needs |
|---|---|
| [#1](https://github.com/stevenkong24/nba2k-squad-analytics/issues/1) Establish architecture documentation and CLAUDE.md | Nothing |
| [#2](https://github.com/stevenkong24/nba2k-squad-analytics/issues/2) Scaffold the Go and React monorepo with unified Make commands | Nothing |
| [#3](https://github.com/stevenkong24/nba2k-squad-analytics/issues/3) Install Docker and verify the local PostgreSQL workflow | #2 |
| [#4](https://github.com/stevenkong24/nba2k-squad-analytics/issues/4) Run checks in GitHub Actions on every push | #2, #5 |
| [#5](https://github.com/stevenkong24/nba2k-squad-analytics/issues/5) Create the PostgreSQL integration test harness | #3 |
| [#6](https://github.com/stevenkong24/nba2k-squad-analytics/issues/6) Implement shared API error, validation, pagination and logging conventions | #2 |
| [#7](https://github.com/stevenkong24/nba2k-squad-analytics/issues/7) Migrate identity tables: users, squads, players, gamertags and memberships | #5 |
| [#8](https://github.com/stevenkong24/nba2k-squad-analytics/issues/8) Implement the append-only audit log | #7 |
| [#9](https://github.com/stevenkong24/nba2k-squad-analytics/issues/9) Migrate build tables and seed NBA 2K27 attribute definitions | #7 |
| [#10](https://github.com/stevenkong24/nba2k-squad-analytics/issues/10) Migrate upload, ingestion and extraction tables | #9 |
| [#11](https://github.com/stevenkong24/nba2k-squad-analytics/issues/11) Migrate game, participant and box-score tables | #10 |
| [#12](https://github.com/stevenkong24/nba2k-squad-analytics/issues/12) Migrate the defensive assignment table | #11 |
| [#13](https://github.com/stevenkong24/nba2k-squad-analytics/issues/13) Migrate lineup and snapshot tables with data-revision triggers | #12 |
| [#14](https://github.com/stevenkong24/nba2k-squad-analytics/issues/14) Set up Playwright end-to-end testing | #3, #4, #5 |

### Player and Build Management

| Issue | Needs |
|---|---|
| [#15](https://github.com/stevenkong24/nba2k-squad-analytics/issues/15) Implement squad and membership management | #6, #7, #8 |
| [#16](https://github.com/stevenkong24/nba2k-squad-analytics/issues/16) Implement player profile persistence | #6, #7, #8 |
| [#17](https://github.com/stevenkong24/nba2k-squad-analytics/issues/17) Implement unique gamertag validation and rename history | #16 |
| [#18](https://github.com/stevenkong24/nba2k-squad-analytics/issues/18) Implement build persistence with nickname, position and physical specifications | #8, #9, #16 |
| [#19](https://github.com/stevenkong24/nba2k-squad-analytics/issues/19) Implement structured build attribute storage and validation | #18 |
| [#20](https://github.com/stevenkong24/nba2k-squad-analytics/issues/20) Store original screenshots safely and detect repeated files | #6, #10, #15 |
| [#21](https://github.com/stevenkong24/nba2k-squad-analytics/issues/21) Define the provider-independent vision extractor and a fake implementation | #2 |
| [#22](https://github.com/stevenkong24/nba2k-squad-analytics/issues/22) Implement the background extraction worker with leases and retries | #10, #20, #21 |
| [#23](https://github.com/stevenkong24/nba2k-squad-analytics/issues/23) Implement the first real vision provider adapter | #22 |
| [#24](https://github.com/stevenkong24/nba2k-squad-analytics/issues/24) Implement build screenshot extraction and validation | #19, #22 |
| [#25](https://github.com/stevenkong24/nba2k-squad-analytics/issues/25) Implement manual build verification and confirmation | #8, #24 |
| [#26](https://github.com/stevenkong24/nba2k-squad-analytics/issues/26) Build the squad roster and player editing interface | #15, #17, #68 |
| [#27](https://github.com/stevenkong24/nba2k-squad-analytics/issues/27) Build the manual build creation and editing interface | #19, #68 |
| [#28](https://github.com/stevenkong24/nba2k-squad-analytics/issues/28) Build the build-screenshot upload and verification interface | #25, #27 |

### Screenshot Ingestion and Game Recording

| Issue | Needs |
|---|---|
| [#29](https://github.com/stevenkong24/nba2k-squad-analytics/issues/29) Create game ingestions from one or more screenshots | #22 |
| [#30](https://github.com/stevenkong24/nba2k-squad-analytics/issues/30) Extract game metadata and both teams' box scores | #29 |
| [#31](https://github.com/stevenkong24/nba2k-squad-analytics/issues/31) Validate extracted box scores with blocking and warning findings | #30 |
| [#32](https://github.com/stevenkong24/nba2k-squad-analytics/issues/32) Implement gamertag matching against registered players | #17, #30 |
| [#33](https://github.com/stevenkong24/nba2k-squad-analytics/issues/33) Suggest builds with evidence, confidence and alternatives | #19, #32 |
| [#34](https://github.com/stevenkong24/nba2k-squad-analytics/issues/34) Persist game review drafts with revision control and value provenance | #31, #32, #33 |
| [#35](https://github.com/stevenkong24/nba2k-squad-analytics/issues/35) Implement game duplicate detection | #11, #34 |
| [#36](https://github.com/stevenkong24/nba2k-squad-analytics/issues/36) Confirm a reviewed game in one transaction | #8, #35 |
| [#37](https://github.com/stevenkong24/nba2k-squad-analytics/issues/37) Retry extraction or continue by hand without duplicating an ingestion | #34 |
| [#38](https://github.com/stevenkong24/nba2k-squad-analytics/issues/38) Implement game list and detail endpoints | #36 |
| [#39](https://github.com/stevenkong24/nba2k-squad-analytics/issues/39) Implement audited corrections to confirmed games | #36 |
| [#40](https://github.com/stevenkong24/nba2k-squad-analytics/issues/40) Void games and expose correction history | #39 |
| [#41](https://github.com/stevenkong24/nba2k-squad-analytics/issues/41) Build the game screenshot upload and progress interface | #29, #37, #68 |
| [#42](https://github.com/stevenkong24/nba2k-squad-analytics/issues/42) Build the game review, correction and confirmation interface | #36, #41 |
| [#43](https://github.com/stevenkong24/nba2k-squad-analytics/issues/43) Create anonymised extraction fixtures and measure accuracy | #23, #30, #31 |

### Analytics Engine

| Issue | Needs |
|---|---|
| [#44](https://github.com/stevenkong24/nba2k-squad-analytics/issues/44) Implement the statistical formula library with explicit missing-data handling | #2 |
| [#45](https://github.com/stevenkong24/nba2k-squad-analytics/issues/45) Implement reliability tiers, adjusted win rate and confidence intervals | #44 |
| [#46](https://github.com/stevenkong24/nba2k-squad-analytics/issues/46) Implement analytics snapshots and recalculation after historical corrections | #13, #39, #44 |
| [#47](https://github.com/stevenkong24/nba2k-squad-analytics/issues/47) Implement individual player statistical aggregation | #45, #46 |
| [#48](https://github.com/stevenkong24/nba2k-squad-analytics/issues/48) Implement rebound share, usage proxy and scoring share as labelled estimates | #47 |
| [#49](https://github.com/stevenkong24/nba2k-squad-analytics/issues/49) Implement build-level performance aggregation | #47 |
| [#50](https://github.com/stevenkong24/nba2k-squad-analytics/issues/50) Implement performance splits by position played for players and builds | #47, #49 |
| [#51](https://github.com/stevenkong24/nba2k-squad-analytics/issues/51) Implement squad-level aggregation | #45, #46 |
| [#52](https://github.com/stevenkong24/nba2k-squad-analytics/issues/52) Implement historical trend series for squads, players and builds | #47, #49, #51 |
| [#53](https://github.com/stevenkong24/nba2k-squad-analytics/issues/53) Implement player and build rankings and comparisons | #47, #49, #50 |

### Lineup and Defensive Analytics

| Issue | Needs |
|---|---|
| [#54](https://github.com/stevenkong24/nba2k-squad-analytics/issues/54) Implement canonical lineup identification and persistence | #13, #36, #39, #40 |
| [#55](https://github.com/stevenkong24/nba2k-squad-analytics/issues/55) Implement lineup records, win rate and core averages | #45, #46, #54 |
| [#56](https://github.com/stevenkong24/nba2k-squad-analytics/issues/56) Implement lineup offensive and defensive indicators and trends | #52, #55 |
| [#57](https://github.com/stevenkong24/nba2k-squad-analytics/issues/57) Implement two-player combination aggregation | #55 |
| [#58](https://github.com/stevenkong24/nba2k-squad-analytics/issues/58) Implement three-player combination aggregation | #55 |
| [#59](https://github.com/stevenkong24/nba2k-squad-analytics/issues/59) Implement build-combination and position-combination aggregation | #55 |
| [#60](https://github.com/stevenkong24/nba2k-squad-analytics/issues/60) Analyse player and build performance with and without each teammate | #49, #57 |
| [#61](https://github.com/stevenkong24/nba2k-squad-analytics/issues/61) Implement lineup search, detail and comparison endpoints | #53, #55, #56 |
| [#62](https://github.com/stevenkong24/nba2k-squad-analytics/issues/62) Implement confirmed defensive assignment storage and correction | #8, #12, #38 |
| [#63](https://github.com/stevenkong24/nba2k-squad-analytics/issues/63) Derive assumed matchups and classify every defender's matchup | #62 |
| [#64](https://github.com/stevenkong24/nba2k-squad-analytics/issues/64) Aggregate opponent production by defender and matchup classification | #45, #46, #63 |
| [#65](https://github.com/stevenkong24/nba2k-squad-analytics/issues/65) Implement position-versus-position and cross-position defensive analysis | #52, #64 |

### Dashboard and User Experience

| Issue | Needs |
|---|---|
| [#66](https://github.com/stevenkong24/nba2k-squad-analytics/issues/66) Define the dark sports-analytics design system and tokens | #2 |
| [#67](https://github.com/stevenkong24/nba2k-squad-analytics/issues/67) Build the app shell, routing and typed API client | #6, #66 |
| [#68](https://github.com/stevenkong24/nba2k-squad-analytics/issues/68) Build shared tables, metrics, reliability badges, forms and page states | #67 |
| [#69](https://github.com/stevenkong24/nba2k-squad-analytics/issues/69) Build accessible trend and comparison charts | #68 |
| [#70](https://github.com/stevenkong24/nba2k-squad-analytics/issues/70) Build the squad overview page | #51, #52, #53, #61, #69 |
| [#71](https://github.com/stevenkong24/nba2k-squad-analytics/issues/71) Build the player list and profile pages | #26, #47, #48, #50, #52, #60, #69 |
| [#72](https://github.com/stevenkong24/nba2k-squad-analytics/issues/72) Build the player and build comparison view | #53, #71 |
| [#73](https://github.com/stevenkong24/nba2k-squad-analytics/issues/73) Build the builds list and build detail pages | #27, #49, #50, #60, #64, #69 |
| [#74](https://github.com/stevenkong24/nba2k-squad-analytics/issues/74) Build the game history page | #38, #68 |
| [#75](https://github.com/stevenkong24/nba2k-squad-analytics/issues/75) Build the game details page | #40, #74 |
| [#76](https://github.com/stevenkong24/nba2k-squad-analytics/issues/76) Build the historical correction, void and restore interface | #39, #40, #42, #75 |
| [#77](https://github.com/stevenkong24/nba2k-squad-analytics/issues/77) Build the searchable lineup database page | #57, #58, #59, #61, #68 |
| [#78](https://github.com/stevenkong24/nba2k-squad-analytics/issues/78) Build the lineup detail and comparison pages | #56, #61, #69, #77 |
| [#79](https://github.com/stevenkong24/nba2k-squad-analytics/issues/79) Build the defensive analysis page | #64, #65, #69 |
| [#80](https://github.com/stevenkong24/nba2k-squad-analytics/issues/80) Build the defensive assignment editor | #62, #63, #75 |

### Lineup Optimisation

| Issue | Needs |
|---|---|
| [#81](https://github.com/stevenkong24/nba2k-squad-analytics/issues/81) Implement transparent lineup component scoring | #45, #55, #56, #60 |
| [#82](https://github.com/stevenkong24/nba2k-squad-analytics/issues/82) Separate historical results, projections and insufficient evidence | #57, #81 |
| [#83](https://github.com/stevenkong24/nba2k-squad-analytics/issues/83) Generate valid lineup candidates and rank them by evidence | #19, #82 |
| [#84](https://github.com/stevenkong24/nba2k-squad-analytics/issues/84) Support balanced, offence, defence and custom optimiser weights | #81 |
| [#85](https://github.com/stevenkong24/nba2k-squad-analytics/issues/85) Generate strengths, weaknesses and explanations for recommendations | #82 |
| [#86](https://github.com/stevenkong24/nba2k-squad-analytics/issues/86) Add opponent composition as an optimiser filter | #82 |
| [#87](https://github.com/stevenkong24/nba2k-squad-analytics/issues/87) Implement optimiser evaluate and recommend endpoints | #83, #84, #85, #86 |
| [#88](https://github.com/stevenkong24/nba2k-squad-analytics/issues/88) Build the interactive lineup optimiser page | #68, #87 |

### Testing, Data Integrity and Refinement

| Issue | Needs |
|---|---|
| [#89](https://github.com/stevenkong24/nba2k-squad-analytics/issues/89) Test the player and build screenshot journey end to end | #14, #26, #28 |
| [#90](https://github.com/stevenkong24/nba2k-squad-analytics/issues/90) Test game ingestion, analytics and correction end to end | #14, #42, #70, #76, #77 |
| [#91](https://github.com/stevenkong24/nba2k-squad-analytics/issues/91) Add a command that verifies derived data against source records | #20, #46, #54 |
| [#92](https://github.com/stevenkong24/nba2k-squad-analytics/issues/92) Measure performance with several thousand games and tune indexes | #38, #46, #61, #87 |
| [#93](https://github.com/stevenkong24/nba2k-squad-analytics/issues/93) Audit accessibility, responsive layout and visual consistency | #70, #72, #73, #78, #79, #80, #88, #90 |
| [#94](https://github.com/stevenkong24/nba2k-squad-analytics/issues/94) Provide backup and restore for the database and screenshots | #3, #20, #91 |
| [#95](https://github.com/stevenkong24/nba2k-squad-analytics/issues/95) Prove data isolation between squads and support for several editions | #40, #53, #61, #64, #87 |
| [#96](https://github.com/stevenkong24/nba2k-squad-analytics/issues/96) Review documentation against the finished product and write a user guide | #90, #93, #94 |

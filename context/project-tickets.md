# Météo Al Haouz — Product spec and implementation backlog

The implementation starts with Terraform state and a local Go API. Tickets 1–4 deliver the backend workflow. Tickets 5–6 deliver the desktop application and external integrations. Tickets 7–8 deploy and verify the AWS environment.

## Implementation requirements

- Use one Go module, Gin for HTTP, and the AWS SDK for Go v2 for AWS calls. Use `cmd/api` for the local executable. Add packages under `internal/` when there is application code to organize. Keep HTTP handlers responsible for request parsing, identity and responses. Implement irrigation calculations as functions independent of HTTP and persistence.
- Manage AWS resources with Terraform from Ticket 1. Keep the state bucket in a separate bootstrap root and add application resources in the application root as each ticket requires them. One Go service serves the API.
- Use checked-in fixtures for repeatable forecast and report tests. Verify normal HTTP flows, resource ownership, irrigation units and preservation of report history. The bulletin and saved reports must remain usable when the imagery or warnings provider is unavailable.
- Use the existing `WeatherReport` repository and root Go module. Place the Angular app under `frontend/`. Use the Stitch and Figma designs where available.

## Product and boundaries

Météo Al Haouz is a desktop web application for small and medium farmers in Al Haouz province, Morocco, and people assisting them. The application supports French and Arabic, with right-to-left layout in Arabic.

The public weather map lets anyone select a location and read the current calendar month’s forecast, rainfall history, and recent drought context. The personal irrigation report answers **how much irrigation to plan for the farm this month**, which plots contribute to the estimate, what changes in a no-rain scenario, and what to check for each crop. A returning farmer can use their saved farm and plantings to do it again without tracing the land from scratch.

The demo uses labelled forecast fixtures with the same fields and units as the future forecast feed. Historical series may use separately sourced observations or labelled fixtures. The report estimates a monthly crop water budget. Daily schedules, harvest dates, yield losses, groundwater availability, soil conditions and livestock management are outside its scope. The supply questionnaire asks for the water available **for crops**.

Define three spatial concepts independently:

| Concept | Meaning |
|---|---|
| **Province boundary** | The area the app supports. Use a checked Al Haouz province polygon when available. The approximate map starting extent is south 30.86, north 31.69, west −8.66, east −7.13, near 31°21′ N, 7°57′ W. A viewport rectangle sets the starting view. The boundary decides coverage. |
| **Farm and crop plots** | The user draws the overall farm area once. Inside it they can draw crop areas by tapping corners or enter the area in hectares where drawing is impractical. A drawn crop area has its own outline and can have a thumbnail. A manually entered area has no invented outline. |
| **Forecast zone** | A stable ID used to look up weather for a point. For the demo, use a few named zones or a small fixed grid with fixtures. Assign each plot a zone using a consistent representative point inside it. Nearby plots can share the same forecast. Their estimated needs still differ by crop, stage and area. Do not assume the prior 22-cell Marrakech–Safi grid is the public Al Haouz coverage. |

The map may pan outside the province. Coverage checks happen when confirming a location or saving a farm, with a short French/Arabic message for locations we cannot serve. Allow a place-name search or coordinate entry with an adjustable pin. Bias search to the province and let the user confirm the result. Provider choice belongs to Ticket 5. Browser geolocation via **Je suis à la ferme** is optional and starts from a button press. If denied, the map and search still work. Display the area for a traced shape in hectares and, for small areas, m². One hectare is 10,000 m². Field boundaries and area are estimates for planning.

## User journeys and design direction

### Public map and monthly bulletin

Use the accepted Stitch pass as the starting point. Simple slim header, logo on the left, French/Arabic control, dark green actions, warm white, Manrope for Latin text, amber for the selected parcel, and one large map. Use a readable Arabic font in the RTL version. A top-down agricultural basemap can deliver the feel of the reference without reproducing its UI. Keep the map viewport fixed while the continuous panel scrolls. Place the bulletin in a continuous panel alongside the map.

1. Unauthenticated visitor opens the Al Haouz map. **Nom du lieu ou coordonnées**, **Je suis à la ferme**, and **Dessiner ma parcelle** are the main controls. Search/geolocation drops a pin the user can move and confirm. A confirmed pin is enough for the public bulletin.
2. Drawing mode shows handles, undo, the area in hectares, and **Terminé**. Finish returns to the bulletin with the same location and shape visible. Keep map zoom and **Carte / Satellite** controls close to the map.
3. Show **Bulletin météo · [current month]**, place, and drawn area if known. The farmer sees the current calendar month for Casablanca automatically. Use the term **Prévu** for forecast values and visually distinguish them from observed history. Keep source/sample attribution compact.
4. The bulletin scrolls vertically. Start with the current month (example **24 mm prévus** versus **38 mm habituellement en décembre**), then a compact table for Tmin, Tmax, humidity, wind and radiation. Follow with **Historique** (past Decembers and the median), **Évolution récente** (12 completed months of rainfall versus typical, with a clearly separate current forecast), and **Sécheresse** (historical SPI-3 or SPEI-3, labelled according to what the data actually is, with a zero line). Don’t label a forecast as an observation or a negative index as a stronger category than the displayed values support.
5. Keep **Voir mon bilan** visible in the desktop header. **Agrandir le bulletin** expands the reading panel, and **Voir la carte** restores the map to the same place. A matching active official warning can appear as a banner. The public view has no login gate.

### First personal report

**Voir mon bilan** takes the user to Cognito’s hosted sign-in/signup. After the redirect, return them to the pending setup with their chosen pin, farm outline, area and target month. Keep the selected language. Retain the draft across the authentication redirect and allow it to be saved to the signed-in account.

1. Ask **Est-ce que vous irriguez cette parcelle ?** with **Pluie seulement / J’irrigue aussi**. Use one big question and clear choices. Rain-only proceeds to crops. If irrigated, ask **Eau disponible pour vos cultures ce mois-ci** with volume, watering hours, or unknown. Only ask for flow rate when the farmer enters hours. If flow is unknown, keep hours as hours and leave volume unknown. Ask the irrigation method where it affects the report. Use one meaningful numeric field at a time.
2. The **crop picker** is the full-colour exception to the white screens. Use an olive/forest background, warm cream and recognisable crop photos. Stack category sections vertically. Example groups are **Maraîchage**, **Grandes cultures**, and **Arboriculture**. The illustrative catalogue uses tomato, potato, wheat, barley and olive. A selected tile gets a visible check, outline and **Ajouté**, and can be toggled off. Confirm the full selection with **Continuer**. Use a complete icon if an image is missing. Catalogue additions require sourced crop coefficients and guidance.
3. **Surface et stade** returns to a white panel with the same farm map. Activate one crop row at a time. **Dessiner sur la carte / Saisir la surface** are equal alternatives. Picking a saved outline highlights its crop row. Picking a crop row highlights its shape. Draw the part occupied by that crop inside the farm boundary, show the live area, and confirm with **Utiliser cette surface**. A manually entered area gets no polygon. Offer **Modifier le contour de la parcelle** separately. Show how much area is left, allow some land to remain unassigned, and prevent obvious double-counting. For a single crop occupying the whole farm, let the farmer reuse the measured area.
4. Confirm the plant stage with short options and a crop-specific order. Show the selected stage in words, then **Valider la tomate** or the matching crop. Continue until each chosen plot has a crop, area and stage. Keep a visible bottom progress strip throughout guided setup (**Eau → Cultures → Surface et stade → Bilan**), with predictable Back/Continue actions. The user can review entered details before generating the report.
5. **Mon bilan d’irrigation** opens as a full-width, scrollable report. **Voir la carte** reopens the same map/selected plot. A split map view is useful during navigation and on the signed-in home. Use the full-width report layout from the revised Stitch design.

### Irrigation report

- One heading, **Mon bilan d’irrigation**, date/month, farm name or location, and farm area. Put **Voir la carte** and **Modifier mes cultures** near the heading. Show **Irrigation à prévoir en décembre** in big m³ and **Pluie prévue en décembre** in mm. Show source attribution and demo status compactly. Avoid redundant filler and a formula accordion on the main report.
- Use **Avec la pluie prévue / Sans pluie** as an optional full-month planning scenario with a comparison at farm and plot level. If inputs are later updated during the current month, an explicit **Si la pluie à venir ne tombe pas** scenario should preserve rain already observed. For the static demo we can use a simple whole-month comparison. Switching scenarios changes the report estimate, while the printed forecast rainfall value still means the forecaster’s expected total.
- Show one readable row per crop plot, then optional expanded sections. Columns can include thumbnail or outline, crop, growth stage, area, water needed with and without rain, and **Voir les conseils**. Sum per-plot needs at the farm level. Compare a shared supply with that total exactly once. If supply is missing, leave it unknown and hide shortage math. Treat water supply as farmer-provided data.
- Example presentation data used in Figma: 0.8 ha in Ourika. Tomato 0.2 ha, flowering, 34/48 m³. Wheat 0.4 ha, tillering, 28/38 m³. Olive 0.2 ha, dormancy, 16/22 m³. Total 78/108 m³ with the forecast/no-rain scenario. Rain forecast 24 mm and historical median 38 mm. These numbers illustrate layout and interaction. The actual app should calculate internally consistent outputs from its fixture inputs and coefficients.
- **À faire sur la parcelle** shows the current stage highlighted in the crop cycle, one check to do now, watering guidance for the farmer’s equipment, and the next stage. Example text structure is **À vérifier en premier**, **Avec votre installation**, **À préparer pour la suite**. Put an image or outlined map thumbnail by each plot when available. Use approved crop guidance rather than generated prescriptions. Stage sensitivity can guide what to check first. A monthly estimate by itself cannot say that a plot can safely wait or prescribe two waterings a week. **Quoi planter ?** is a later catalogue enhancement if a credible local planting calendar is available. Keep it distinct from advice for crops already planted.
- On rain-only farms, show the estimated gap after expected effective rainfall as a water deficit. Don’t present a shortfall as completed watering or assume that irrigation is available. On irrigated farms with an entered supply, show the farmer’s stated available m³ and any estimated shortage. Even when hours but no flow are known, show an estimated irrigation need where the calculation has enough inputs.

### Returning farmer

After sign-in with no pending draft, land on **Mes parcelles**. The map opens on saved farm outlines and crop plots. The continuous panel on the left starts with **Ce qui a changé**, then flat field rows with crop name, stage and next action. Map selection and list selection are linked. The left panel collapses for a map overview, and the report can expand full width. **Mes bilans** shows saved monthly reports. **Ajouter une parcelle** and **Ajouter une plantation** reuse the existing draw/setup screens.

Example: **Parcelle du puits · Ourika · 0,8 ha · Bilan à revoir**. Show **Le besoin estimé est passé de 78 à 90 m³** only when both calculations have actually been produced. On return, prefill the saved field and crop, and ask only about growth stages and water supply that may have changed. Starting another crop cycle creates a planting record on the same plot. Archived reports continue showing their original inputs and estimates.

Use map colour for a specific **report state** (amber **Bilan à revoir**, blue or green **Bilan à jour**, grey **Aucun bilan ce mois-ci**). Pair it with text or an icon. A named map layer can show regional rainfall departures separately. Keep selection visually obvious regardless of which map layer is active.

## Calculations and data contracts

All app inputs have named units. Use raw numeric values in the API. Format French/Arabic labels and decimal separators in Angular. A forecast row describes a zone and a calendar month, with a revision identifier. The first implementation can load a checked-in JSON file behind one straightforward forecast access function. The field names below are proposed and can be finalized in Ticket 3.

| Forecast field | Unit and meaning |
|---|---|
| `zoneId`, `targetMonth` | Stable forecast zone and ISO month `YYYY-MM` |
| `forecastRevisionId`, `dataCutoff`, `modelVersion` | Distinguish the published revision, last observation date it used, and model version. For fixtures use clearly synthetic identifiers and source. |
| `precipitationMm` | Total rainfall for the target month, in mm |
| `meanDailyMinTempC`, `meanDailyMaxTempC` | Average daily lows and highs over the month, in °C |
| `meanRelativeHumidityPct` | Relative humidity as 0–100 percent |
| `meanWindSpeed2mMps` | Average wind at 2 m, m/s |
| `meanDailySolarRadiationMjM2` | Average daily incoming shortwave radiation, MJ/m²/day |

Use the FAO-56 monthly adaptation of Penman–Monteith for reference evapotranspiration (ETo). The weather values for temperature, humidity, 2 m wind and radiation feed it, with location (latitude, elevation), target calendar month and any adjacent temperature information needed for the selected monthly soil heat flux method. Incoming solar radiation is used to derive net radiation. Document the selected assumptions before implementing the function. Keep computed ETo in mm/day until multiplying by the number of days in the target month. Watch height, humidity fractions, radiation units and monthly versus daily sums when connecting a real forecast feed.

- `ETc monthly = Kc × monthly ETo`, using a sourced crop/stage coefficient with explicit treatment of the stage supplied for the month. Preserve the coefficient used in saved results if doing so keeps the result reproducible.
- Precipitation feeds the **effective rainfall** estimate. Choose and document the effective rainfall method in Ticket 4 before implementing it. A simple prototype approximation should be named as such and kept separate from the FAO equation. The no-rain comparison uses zero effective rainfall in the whole-month demo.
- `net irrigation mm = max(0, ETc mm − effective rainfall mm)` for the simplified budget, without a soil-water storage model. `net m³ = net mm × hectares × 10`. If a supported irrigation efficiency is known, `gross m³ = net m³ / efficiency` (as a fraction). If efficiency is unknown, label and report net demand. Compare a delivered supply to gross need only when both numbers are comparable. Make scope and units clear in the UI.
- When the farmer enters flow and time, `available m³ = hours × L/s × 3.6`. Example: four hours at 5 L/s is 72 m³. Hours without flow do not imply a volume. A value explicitly entered as zero differs from an unknown value.
- SPI-3 or SPEI-3 can add drought history. They are separate from the irrigation calculation. Display historical observed values and any future estimated index distinctly. The forecast contract and report must work if the drought series is unavailable.

The entities below describe the logical data model. DynamoDB keys and item types follow the required access patterns.

| Entity | Minimum information and purpose |
|---|---|
| **User** | Cognito subject (`sub`) as the owner identity. A profile record is only necessary for app data such as a preferred locale if we choose to persist it. No app password record. |
| **Farm** | ID, owner, name, location, optional GeoJSON outline and area. One report is for an entire farm. |
| **Plot** | ID, farm, area, optional interior outline and zone reference. A plot is reusable across cycles. Manual area entry keeps geometry optional. |
| **Planting** | Plot, crop selection, current stage, and optional planting date/cycle info as needed. Active planting can change without changing the plot. |
| **Forecast** | Zone, month, six numeric variables, source, cutoff, model version, immutable revision. Find the latest published revision for a zone and month. |
| **Report** | Owner, farm and target month, creation time, exact forecast revision(s), plot/planting/area and supply snapshots, irrigation method, totals and per-plot results, and optionally a reference to the revision it supersedes. An archived report renders from its saved data. |
| **Weather warning and push subscription** | The warning keeps official level, phenomenon, named area, validity window and source link. A push subscription belongs to an opted-in browser/user. Add these in Ticket 6. |

The proposed REST routes below describe the required operations. Finalize request and response contracts in the corresponding tickets.

- Public: `GET /health`, a published forecast lookup such as `GET /api/forecasts/{zoneId}/{month}`, and the data needed for the bulletin history. The UI chooses the current month automatically in `Africa/Casablanca`. Optionally resolve a map location through static zone geometry or a small lookup endpoint. A month-aware public URL is helpful for caching across calendar rollover and requires no visible month picker.
- Private: a protected identity smoke route (for example `GET /api/me`), farm read/write/list, plot and planting save/update as needed, report creation and report list/read, and later selected plot imagery and push subscription actions. A report can take farm ID, current questionnaire inputs, and the forecast revision(s) the user reviewed or have the backend choose and expose the current ones consistently. Never trust an owner ID from a request payload. Resolve the caller from validated Cognito identity and scope every private lookup to that user.
- Starting report revisions could be another `POST` under the same report creation operation with an explicit reference to the prior snapshot. Avoid a custom endpoint for every wizard screen. Keep draft form state in Angular until saving the relevant farm/planting or requesting the report.

## Architecture and integration behavior

### App path

```text
Browser → CloudFront → private S3 for the Angular browser build
          CloudFront → API Gateway → Bulletin API (Go/Gin) → DynamoDB
Browser ↔ Cognito hosted sign-in/signup

Future Python train job → versioned approved model artifact in S3
Future Python prediction job → published forecast revisions in DynamoDB
```

Run Gin as a local HTTP server first. Use Cognito managed login for Angular (OAuth authorization code flow with PKCE for a public browser client). The browser client has no client secret. For direct local requests, the API must verify claims using an established JWT/OIDC helper and Cognito’s issuer keys before trusting them. When deployed, configure the API Gateway JWT authorizer and extract the validated subject from the Lambda request context. Pick one authenticated identity path per mode and test it. Angular sends access tokens to the app API. The public forecast stays unauthenticated. Private reads always check ownership, including report history and imagery for saved plots. Verify callback and logout URLs for the local and deployed frontend in their own tickets.

Angular is the chosen frontend. Use standalone components, TypeScript and Angular signals for local and derived state. Use Angular forms for the wizard and preserve answers across runtime locale changes. Tailwind and Transloco are candidates for styling and translations. Set the document’s language and text direction, test French numbers and Arabic mixed with Latin units, and keep the map itself geographically oriented. Leaflet is the candidate map library. Static build output goes to S3. CloudFront supplies HTTPS, an SPA route fallback and API origin routing. PDF exports, SST-like frameworks and custom auth screens are outside the initial build.

Use DynamoDB to persist farms, plantings and reports. Design keys around ownership and the required list, read and write operations. Use the Terraform-managed development resources for AWS integration checks. Keep zone and forecast fixtures and the crop catalogue in JSON for the demo. Use the AWS SDK for Go v2 for DynamoDB and any AWS storage calls. Use the SDK credential chain with a local profile and a deployment role. Keep secrets outside the repository. For images, public Angular assets and private crop images/model artifacts can have distinct S3 access boundaries even if one service hosts them.

### Published forecasts, report revisions and caching

- Clicking **Voir le bulletin** does a read of the current published forecast. It can hit CloudFront or read the same revision from the origin. The Go read path has no dependency on a Python request or an external dataset fetch. The demo can replace a fixture revision manually to exercise refresh.
- Store one row per zone, calendar month and published revision. Public responses may bundle several zone rows where the map uses them. Keep a simple way to find the latest for a zone and month. Cache policy includes every URL field that changes the forecast response. For private/authenticated content, disable response caching and make sure the token still reaches the API. DAX and API Gateway response caching were considered and are unnecessary for the initial scale.
- The planned Python refresh checks for newly available observations roughly **every three days**, fetches only missing dates and logs what was received. If the cutoff did not advance and the model/input revision is unchanged, reuse the forecast. Compute candidates with an approved model, validate for missing/impossible values and compare per zone to the **last published revision for the same target month**. New target months need an initial publication. Define a publication threshold that accounts for absolute changes when the previous value is near zero. A large valid change triggers an update and internal review as appropriate. A failed run preserves the last published revision. If nothing exists for this month, display the unavailability or explicit demo fixture rather than silently presenting the prior month as current.
- Plan on a roughly three-day forecast response TTL, with a test around calendar rollover. When a valid candidate is published, **write the revision and update the latest pointer first**, then invalidate the affected CloudFront forecast path(s) if freshness matters before TTL expiry. If a response bundles all zones, invalidate that bundled response. If there is no material change, the same publication may be served after the cache expires and refills. The cache stores a response. The database is the authority for what is published. A saved report still uses its original revision even when the cache and public map change. Use a new saved snapshot when the farmer refreshes.
- When a new forecast revision is published, the next public read after cache refresh returns that revision. Existing reports retain their inputs. The application marks outdated reports **Bilan à revoir** and offers to create a new snapshot. A real in-month revision requires a model evaluated for in-month inputs or, for rainfall, observed rain to date plus a separately estimated remainder. A report for *remaining irrigation* would also need watering already applied. The v1 report is a full-month budget.

### Satellite imagery

Keep a normal basemap across Al Haouz. Request processed Sentinel‑2 L2A imagery for the selected polygon or small area and date, using the Copernicus/Sentinel Hub Process API. Credentials stay on the backend. The UI’s **Photo / Végétation / Humidité** labels refer to natural colour, NDVI and NDMI. Each view uses the same outline and shows the capture date and a simple legend. NDVI is a vegetation signal, NDMI a moisture-related vegetation signal. A low value or change by itself does not diagnose a crop disease, measure root-zone moisture or dictate an irrigation amount. SAVI, date-to-date comparison and wider tile generation are extensions.

Cache the processed image by area/plot, capture date and layer. For the report, use a natural-colour thumbnail or vector outline to preserve the report layout when imagery is unavailable. Prefer a recent clear capture over the plot. If a newer capture is cloudy or the request fails, use the last usable image with its date, or let the ordinary map/outline stand in. Use on-demand retrieval for selected plots and limit requests to the required area and resolution. A scheduled refresh for selected plots is optional. Use an HTTP timeout for external requests and the AWS SDK for AWS calls.

### Official warnings and notifications

The source is **Maroc Météo terrestrial vigilance**, separate from the fixture/model forecast. Select the ingestion technique after verifying the geographic coverage and format exposed by the portal. An opt-in web push notification is part of the build after the core app works. The first live path should also have a saved fixture so the demo doesn’t depend on a warning being active that day. Check warnings on their own schedule.

- Normalize the phenomenon, severity, geography, start/end time, source link and last checked time. If the source only gives province-level scope, show it as such. Match the farmer’s location against the supported resolution of the alert. Display active warning status on the public bulletin and in the relevant private farm/report view.
- Use **yellow in-app and orange/red push** as the default for opted-in users. If the push threshold is lowered to yellow, it includes every higher severity. Maroc Météo’s detailed vigilance bulletins are systematically produced for orange/red; yellow may be a map-level observation. Preserve official labels and do not infer a warning from our forecast delta.
- Use Web Push with a service worker on the app’s HTTPS origin. Ask after the farmer explicitly enables alerts. Send one notification per relevant official warning and subscription for the same status, with a link back to the app. A severity upgrade may warrant a new notice. Store enough information to avoid resending on each poll. The in-app warning works when permission is declined. When the source is unavailable, show unknown/stale status as appropriate. Reserve an all-clear status for a successful, current source check. A warning can visually de-emphasize the monthly forecast but does not recalculate it.

### Python and MLOps context for eventual integration

The Go Bulletin API reads published weather rows. Future scheduled model jobs can use one Python container with `retrain` and `repredict` entry points. If the forecast producer exposes an endpoint, an adapter can publish its results using the same weather-row contract. Model training, scheduled inference and publication are future integration work.

- Approximate six-month retrain job produces a candidate. Compare it to the deployed model on the same chronological evaluation window and cutoff protocol, with a seasonal reference. Promote an approved artifact by version to S3 and retain the old version for rollback. Check compute fit before choosing whether both jobs run on the same Lambda deployment. The planned three-day job loads the approved artifact and does inference, not training.
- Use timeouts and bounded retries with backoff for producer requests. Keep the last published forecast on failed refresh. Do pre-publication checks and delta decisions inside the job. Model accuracy requires later observations. A debug run summary can go to S3 for optional analysis. No need for DynamoDB Streams/DAX/Athena in v1.
- Evaluate a future Al Haouz model on its own geography, cutoff and holdout period. The prior regional Random Forest benchmark was **16.42 mm/month MAE on 2024–2025** across the earlier 22 Marrakech–Safi cells.

## Implementation tickets

### 1. Terraform bootstrap and local Go API

**Scope**

- Reconcile the existing bootstrap and application backend configurations. Use the bootstrap root to provision the private S3 state bucket with versioning, encryption, public access blocking and a destroy safeguard. Keep bootstrap state local with a secure backup.
- Configure the application root to use the provisioned bucket, a dedicated state key and S3 locking. Validate the configuration and review the bootstrap plan before apply. Commit provider lockfiles where applicable. Exclude Terraform state, working directories, saved plans and secrets from Git.
- Reuse the root Go module and add the Gin entry point at `cmd/api/main.go`. Serve a JSON response at `GET /health`, bind to loopback by default, and document how to start the API and verify the endpoint.

**Acceptance criteria**

- The bucket configuration is verified in AWS and the application Terraform root initializes against its S3 backend. Verify the persisted app state object when Ticket 2 first applies app resources.
- The documented Go command starts the local API, `GET /health` returns the documented JSON response, and Go build and test checks pass.

### 2. Cognito and endpoint protection

**Scope**

- Provision a Cognito user pool, managed login domain and public browser app client through the application Terraform root. Configure authorization code flow with PKCE and the callback and logout URLs for local development. Expose the non-secret identifiers and document how to obtain a test access token.
- Implement Gin authentication middleware for local requests. Use Cognito issuer keys to verify signatures, validate the expected issuer, app client, expiry and access-token use, then pass the verified `sub` to protected handlers. Add a protected identity endpoint such as `GET /api/me`. Keep public routes anonymous. Configure deployed callbacks and the gateway authorizer in Ticket 7.

**Acceptance criteria**

- The first application apply writes state to the configured S3 backend key.
- A Cognito access token returns the signed-in subject. Missing, invalid, expired and ID tokens are rejected on the protected route. The health route remains accessible without authentication.

### 3. Farms, crop plots and fixture weather

**Scope**

- Define the `Farm → Plot → Planting` contract and DynamoDB access patterns. Provision the required development storage through Terraform. Support farm creation, listing, retrieval and updates, with the plot and planting operations used by the setup and returning-farmer workflows. Retain the plot when a new planting cycle starts.
- Scope all farm, plot and planting operations to the authenticated owner. Validate crop, stage, area and geometry inputs, including plot containment and duplicate area where geometry allows checking it. Support manually entered area and leave its geometry absent.
- Package labelled Al Haouz fixtures with zone, month, weather variables, revision metadata and bulletin history. Include two distinct forecast revisions for report testing. Expose public lookups by zone and month and the metadata needed for the current-month bulletin in `Africa/Casablanca`.

**Acceptance criteria**

- An authenticated user can create a farm with two crop plots, edit a growth stage and retrieve the saved farm. A second account cannot list, read or update it.
- An unauthenticated forecast request returns the requested zone and month with documented units, revision metadata and demo attribution. A missing month follows the documented unavailable response.

### 4. Questionnaire, farm water report and report revisions

**Scope**

- Define the supported crop and growth-stage catalogue and questionnaire inputs. Support rain-only and irrigated farms, known or unknown crop water supply, direct volume or hours with optional flow, and the irrigation method where relevant. Preserve the distinction between zero and an unknown value.
- Implement the FAO-56 ETo calculation and the documented effective-rain approximation independently of the HTTP layer. Calculate per-plot and whole-farm needs with forecast rain and with zero effective rainfall. Compare shared supply to the farm total once, using comparable units and quantities. Include sourced crop guidance.
- Implement report creation, listing, retrieval and regeneration. Save an immutable snapshot of the inputs, forecast revisions, coefficients used and calculated results. Mark reports **Bilan à revoir** when relevant source inputs change.

**Acceptance criteria**

- A signed-in farmer can create and reopen a farm-wide monthly report through the API. A hand-calculated case verifies the unit conversions and totals. Rain-only and unknown-supply cases display the appropriate deficit or estimate.
- Regeneration with a different forecast revision or edited planting saves a new report. The old report retains its original inputs and results. Private report routes enforce ownership. This verifies the complete backend workflow before Angular integration.

### 5. Angular desktop application

**Scope**

- Build the public Al Haouz map and vertical bulletin with place or coordinate search, optional browser geolocation, location confirmation and boundary drawing. Support French and Arabic at runtime, including RTL, locale-aware values and units.
- Implement Cognito sign-in and restore the map selection, chosen language and in-progress setup after login. Build the water questionnaire, crop picker, plot area and growth-stage forms, and the full-width report with the no-rain comparison.
- Build **Mes parcelles** with linked map and list selection, **Ce qui a changé**, farm and planting actions, and **Mes bilans**. Support an outline thumbnail before the imagery integration.

**Acceptance criteria**

- A first-time visitor can select or trace a farm, view the public bulletin, sign in with the draft preserved, and complete and reopen a saved report.
- A returning farmer can revise inputs or use a new forecast revision and create a new report while retaining access to the original.
- French and Arabic desktop views display the correct text direction and units. Switching between map and expanded report preserves the selection.

### 6. Copernicus layers and weather alerts

**Scope**

- Confirm that Sentinel Hub can serve a selected Al Haouz plot. Implement natural colour, NDVI and NDMI layers with acquisition date, legend, caching and outline fallback. Keep provider credentials server-side.
- Validate the available Maroc Météo vigilance source and normalize geography, warning type, severity, validity and attribution. Add in-app warnings and opt-in Web Push. Poll independently of the forecast refresh and deduplicate by warning, severity and subscription. Use yellow in-app and orange/red push as the default thresholds.
- Keep provider failures isolated from the bulletin and irrigation report. Maintain labelled recorded fixtures for reproducible testing. Add required AWS resources through Terraform when the deployed integration is introduced.

**Acceptance criteria**

- When provider access is available, a saved plot shows dated natural-colour imagery and both index layers. An unavailable image falls back to the outline. Record any live access blocker and verify the fallback.
- A matching active warning shows its source and validity period and sends one push to an opted-in subscription when it meets the threshold. Repeated polling preserves deduplication. Expired, green and non-matching warnings generate no push. Verify the flow with a recorded warning if live ingestion is unavailable.

### 7. AWS deployment with Terraform

**Scope**

- Deploy the Go API as one Lambda behind API Gateway HTTP API. Configure a scoped execution role, CloudWatch log retention, route-level Cognito authorization and access-token enforcement. Pass the validated subject to the application’s ownership checks.
- Serve Angular from a private S3 origin via CloudFront with Origin Access Control. Configure frontend SPA fallback, deployed Cognito callback and logout URLs, and separate behavior for public forecasts and authenticated API requests. Forward authorization on private requests with caching disabled. Preserve API status codes.
- Build deployable Go and Angular artifacts. Give the Lambda package a traceable version or content hash and document the static asset upload. Review the plan and expected costs before applying. Add a Terraform-managed warning poll trigger when the deployed warning integration is ready.

**Acceptance criteria**

- At the HTTPS URL, the public bulletin loads, direct frontend routes work, and a signed-in user can save a farm, generate a report and reopen it after signing in again.
- A second user cannot retrieve the report. Public forecast caching follows the configured policy, authenticated responses bypass caching and API errors keep their status codes. The fixture-backed workflow remains available during provider failures.

### 8. Deployment reproducibility and operational documentation

**Scope**

- Document setup, configuration inputs, artifact builds, Terraform plan and apply, Angular upload and smoke checks from a clean checkout. Record the build and Terraform validation commands. Re-run the deployed-stack plan with matching inputs and artifacts to identify drift.
- Document recurring costs, the retained data and artifacts, how to redeploy the last working version, and how to review app teardown. Keep the bootstrap state bucket in its separate Terraform root and identify data that requires backup before teardown.

**Acceptance criteria**

- The documented commands build the app and produce the expected infrastructure plan from a clean checkout. Any remaining plan differences are accounted for. Hosted smoke checks pass.
- The repository documents deployment, recovery and the proposed effect of cleanup on app data, AWS resources and Terraform state.

## End-to-end demo scenario

Open the public map, select Ourika, draw a farm and compare forecast rainfall with the historical median. Sign in through **Voir mon bilan**, complete the water questionnaire, add two crop plots and generate the monthly report. Compare forecast-rain and no-rain estimates. Reopen **Mes parcelles**, update a planting and create a revised report. Verify that the previous report is still available. Where enabled, verify the imagery layer controls and use a recorded alert to demonstrate warning behavior.

## References and prior project files

- [Terraform S3 backend and locking](https://developer.hashicorp.com/terraform/language/backend/s3) and [Terraform backend configuration](https://developer.hashicorp.com/terraform/language/backend).
- [Community Go project layout](https://github.com/golang-standards/project-layout), [official Go module organization guide](https://go.dev/doc/modules/layout) and [AWS SDK for Go v2](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2).
- [Cognito authorization endpoint](https://docs.aws.amazon.com/cognito/latest/developerguide/authorization-endpoint.html), [API Gateway JWT authorizer](https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-jwt-authorizer.html) and [CloudFront path invalidation](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/invalidation-specifying-objects.html).
- [Al Haouz topographic map](https://fr-fr.topographic-map.com/map-jj7m2/Province-d-Al-Haouz/) for the approximate viewport and [geoBoundaries API](https://www.geoboundaries.org/api) as a candidate boundary source. Verify the chosen province feature before implementation.
- [FAO-56 monthly ETo guide](https://www.fao.org/4/x0490e/x0490e08.htm) and [FAO evapotranspiration concepts](https://www.fao.org/4/x0490e/x0490e04.htm). Use verified crop/stage sources for the actual catalogue and preserve source metadata needed to explain the figures.
- [Copernicus Sentinel Hub Process API](https://documentation.dataspace.copernicus.eu/APIs/SentinelHub/Process.html), [Sentinel‑2 examples](https://documentation.dataspace.copernicus.eu/APIs/SentinelHub/Process/Examples/S2L2A.html), [quotas](https://documentation.dataspace.copernicus.eu/Quotas.html) and [FairGrow case study](https://dataspace.copernicus.eu/cases/satellite-pass-soil-sensor-fairgrow-brings-sentinel-2-small-growers-57-languages).
- [Maroc Météo Vigilance](https://vigilance.marocmeteo.ma/?q=fr), [vigilance guide](https://vigilance.marocmeteo.ma/?q=fr%2Fmeteo%2Fguide) and [Web Push API](https://www.w3.org/TR/push-api/).
- [Team research repo](https://github.com/MarouaID/projet-secheresse), which is independent of the app implementation ticket sequence.
- Prior model work: `/Users/mac/Desktop/DroughtProject/findings/regional/` and this workspace’s `RabatReplication/`. These are research references. Their coverage, cutoffs and reported scores belong to those experiments.

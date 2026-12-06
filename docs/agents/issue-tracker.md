# Local Markdown issue tracker

- Keep one directory per feature under `.scratch/<feature>/`.
- Save the spec as `.scratch/<feature>/spec.md`.
- Save each ticket as `.scratch/<feature>/issues/<NN>-<slug>.md`, numbered from `01`.
- Record triage state with a `Status:` line near the top of the ticket. Use the values in `triage-labels.md`.
- Append discussion under `## Comments`.
- Close completed implementation tickets with `Status: resolved` and record the commit and verification under `## Comments`.

To publish, create the spec or ticket at the appropriate path. To fetch, read the supplied path or resolve the ticket number within the feature.

## Wayfinding

- Store the map in `.scratch/<feature>/map.md` and each ticket in `issues/`.
- Record ticket kind with `Type:` and dependencies with `Blocked by: NN, NN`.
- A ticket is available when it is open, unclaimed, and all listed blockers are resolved.
- Set `Status: claimed` to claim a ticket. Add an `## Answer` and set `Status: resolved` to resolve it. Add a link to the answer in the map.

# LDE Contribution and Review Workflow

LDE 1.2 adds persistent contribution artifacts and independent entity review.

## Contribution kinds

- `research`: technical findings and source notes.
- `design`: architecture, API and data-model proposals.
- `patch`: proposed code changes represented as text for later repository integration.
- `test-plan`: validation plans and expected behavior.

Each contribution is linked to a project and task. The author must be the entity assigned to that task. Bodies are limited to 64 KiB. The author cannot review their own contribution.

## Review decisions

- `approve`: marks the artifact accepted.
- `request-changes`: returns it for revision.
- `reject`: records a rejected contribution.

A review requires a distinct registered entity and a non-empty rationale. Review decisions and events are persisted.

## CLI

```sh
linuxverse lde contribution list [PROJECT_ID]
linuxverse lde contribution submit \
  --project PROJECT_ID --task TASK_ID --author ENTITY_ID \
  --title "Service API proposal" --kind design \
  --body "Describe the proposed API contract here."
linuxverse lde contribution review CONTRIBUTION_ID \
  --reviewer debian --decision approve \
  --comment "The design meets the agreed interface requirements."
```

## Safety and integration boundary

Contribution content is stored as data. The current implementation does not parse or execute submitted code, apply patches, access Git credentials, push commits, merge pull requests or deploy services. An accepted contribution is a reviewed artifact, not an automatic repository change.

The next integration stage can export accepted artifacts into a review branch or pull request through scoped GitHub permissions. Protected branches and human approval remain authoritative.

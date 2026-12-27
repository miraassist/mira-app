# Releasing the Mira service and the HA app

Step by step, in this order. The integration is released from its own repository, with its own guide:
[miraassist/mira, docs/releasing.md](https://github.com/miraassist/mira/blob/main/docs/releasing.md). When both are
released together, this repository goes first. What the workflow does and why: [System](system.md), section 10.

**Nothing is published that the maintainer has not seen.** The title and the notes are in
[release-notes.md](release-notes.md), are shown to the maintainer in full, and only their go allows the tag. The
workflow publishes exactly this file and ends before anything is published when it has no title or no notes for the
tag's version.

## What has to be written

| What | Where | Who sees it |
|---|---|---|
| **Title** `X.Y.Z: <what is new, in a few words>` | `docs/release-notes.md`, first line, after `# ` | the Updates page of Home Assistant where the service runs as a container; the list of releases |
| **Notes** (New, Changes, Fixes) | `docs/release-notes.md`, below the title | everyone who opens the release |
| **Changelog** `## X.Y.Z` | `app/CHANGELOG.md` | the update dialog of the HA app |

The title names the one to three things a user notices most, without the `v`:

- Right: `0.58.0: Token usage, UV index and better routine suggestions`
- Right, for a patch: `0.51.1: Adding Mira works again`
- Wrong: `v0.57.0`, `0.57.0`, `Mira 0.40.0`

## Steps

1. **Version.** A patch for fixes, a minor version for features or changed configuration. On `main`, with everything
   merged that belongs to it: `scripts/version.sh X.Y.Z`. `app/config.yaml` is not touched; the workflow sets it.
2. **Texts.** Update the guide and cross-check the user-facing documents (CLAUDE.md, Releasing). Write the section
   `## X.Y.Z` in `app/CHANGELOG.md`, and the title and the notes in `docs/release-notes.md`, in place of the last
   release's. They are for users; a raised `MinIntegration` is said first.
3. **Show the title and the notes to the maintainer** and wait for the go. What is shown is the output of

   ```sh
   scripts/release-notes.sh X.Y.Z
   ```

   in full, not a summary: it is exactly what will be published. A go for something else (a merge, the release as
   such) is not a go for the texts. Changed afterwards, they are shown again.
4. **Check and commit.** Commit, then `scripts/check.sh --release`. It has to pass.
5. **Tag.** At once after the check:

   ```sh
   V=X.Y.Z
   git tag "v$V"
   git push origin main "v$V"
   ```

6. **Wait for the workflow.** The first job creates the release as a draft with the title and the notes, the last one
   sets the app's version on `main` and publishes the release. `gh` needs an account that may write to miraassist.

   ```sh
   gh run list -R miraassist/mira-app --workflow release.yml --limit 1
   gh run watch <id> -R miraassist/mira-app --exit-status
   git pull --ff-only origin main
   ```

7. **Look at the result.** The title and the notes are the ones from step 3, and `isDraft` is `false`:

   ```sh
   gh release view "v$V" -R miraassist/mira-app --json name,isDraft,body
   ```

8. **The integration**, when it is released too: its guide, with the same title.

## When something fails

- **The workflow is red:** the release stays a draft and nothing is offered. Find the cause
  (`gh run view <id> -R miraassist/mira-app --log-failed`), fix it, set the tag anew on the fixed commit
  (`git tag -f "v$V"`, `git push -f origin "v$V"`) and go on from step 6.
- **"no title for X.Y.Z" or "no notes":** `docs/release-notes.md` is still the last release's or incomplete. Back to
  step 2; the maintainer sees the texts before the tag is set anew.
- **A published text is wrong:** show the maintainer the corrected one first, then
  `gh release edit "v$V" -R miraassist/mira-app --title "…" --notes-file <file>`, and correct `docs/release-notes.md`.

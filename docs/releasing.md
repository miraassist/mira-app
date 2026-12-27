# Releasing the Mira service and the HA app

Step by step, in this order. The integration is released from its own repository, with its own guide:
[miraassist/mira, docs/releasing.md](https://github.com/miraassist/mira/blob/main/docs/releasing.md). When both are
released together, this repository goes first. What the workflow does and why: [System](system.md), section 10.

**A release is done when its title and its notes are on GitHub and step 7 says so**, not when the workflow is green.
The workflow cannot know either: it names the release after the tag (`v0.57.0`) and fills in only a list of commits.

## What has to be written

| What | Where | Who sees it |
|---|---|---|
| **Title** `X.Y.Z: <what is new, in a few words>` | the GitHub release | the Updates page of Home Assistant where the service runs as a container; the list of releases |
| **Notes** (New, Changes, Fixes) | the GitHub release | everyone who opens the release |
| **Changelog** `## X.Y.Z` | `app/CHANGELOG.md` | the update dialog of the HA app |

The title names the one to three things a user notices most, without the `v`:

- Right: `0.58.0: Token usage, UV index and better routine suggestions`
- Right, for a patch: `0.51.1: Adding Mira works again`
- Wrong: `v0.57.0`, `0.57.0`, `Mira 0.40.0`

## Steps

1. **Version.** A patch for fixes, a minor version for features or changed configuration. On `main`, with everything
   merged that belongs to it: `scripts/version.sh X.Y.Z`. `app/config.yaml` is not touched; the workflow sets it.
2. **Texts.** Update the guide and cross-check the user-facing documents (CLAUDE.md, Releasing). Write the section
   `## X.Y.Z` in `app/CHANGELOG.md`. Write the **title** and the **notes** now, before the tag, the notes into a file
   outside the repository. They are for users; a raised `MinIntegration` is said first.
3. **Check and commit.** Commit, then `scripts/check.sh --release`. It has to pass.
4. **Tag.** At once after the check:

   ```sh
   V=X.Y.Z
   git tag "v$V"
   git push origin main "v$V"
   ```

5. **Title and notes.** The first job creates the release as a draft. Set both in one command as soon as the draft is
   there, while the image is still being built: then the release never appears without them. `gh` needs an account
   that may write to miraassist.

   ```sh
   TITLE="$V: <what is new, in a few words>"
   gh release edit "v$V" -R miraassist/mira-app --title "$TITLE" --notes-file <notes file>
   ```

6. **Wait for the workflow.** The last job sets the app's version on `main` and publishes the release.

   ```sh
   gh run list -R miraassist/mira-app --workflow release.yml --limit 1
   gh run watch <id> -R miraassist/mira-app --exit-status
   git pull --ff-only origin main
   ```

7. **Look at the result.** The title begins with `X.Y.Z: `, `isDraft` is `false`, and the notes are yours:

   ```sh
   gh release view "v$V" -R miraassist/mira-app --json name,isDraft,body
   ```

8. **The integration**, when it is released too: its guide, with the same title.

## When something fails

- **The workflow is red:** the release stays a draft and nothing is offered. Find the cause
  (`gh run view <id> -R miraassist/mira-app --log-failed`), fix it, set the tag anew on the fixed commit
  (`git tag -f "v$V"`, `git push -f origin "v$V"`) and go on from step 5: set the title and the notes again.
- **The title or the notes are missing after publishing:** run the command of step 5; it also works on a published
  release.

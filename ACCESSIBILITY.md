# Accessibility

swarmhealth has a command-line mode and a small status web page.
Accessibility commitments:

- Status is never colour-only: every target is labelled in words
  (up / degraded / down) in the terminal table, the JSON API and the
  web page; colour is decoration on top of the words.
- The status page is plain semantic HTML (headings, a real table with
  header cells), readable by screen readers, usable without JavaScript,
  and zoomable — no canvas, no animation, no auto-refresh.
- `-once` output is plain text, pipeable into other tools, with a
  documented exit code (0/1/2) so scripts do not have to parse prose.
- Errors go to stderr with a plain-language message and a non-zero
  exit code, never a stack trace alone.
- Documentation uses headings, lists and code blocks that render well
  with assistive technology; the demo is given as text, not a screenshot.

Found an accessibility problem? Please open an issue — it will be treated
as a bug.

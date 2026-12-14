# Deterministic fixture target

This directory is a six-page static site served by the `fixture` nginx container in `eval/compose.eval.yml`; it is plain HTML with no build step, no JavaScript and no external assets, so `http://fixture/` returns the same link graph and the same `ledger` / `settlement` vocabulary on every run and a collection case can assert on both a page count and a keyword without depending on the public internet.

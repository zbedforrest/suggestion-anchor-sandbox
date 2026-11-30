<!-- prism:summary:v1 -->
### PRism review: merge confidence 4/5
Minor findings worth a look before merge.

**Since last review:** 1 new · 2 still open · 1 fixed

- **[MEDIUM]** New pagination cursor is not URL-encoded, so cursors containing + are corrupted — [`list.go:40`](https://github.com/acme/example/pull/1#discussion_r1004)
- **[MEDIUM]** **Held this round, thread still open:** Timeout error is swallowed and the request reports success to the caller — [`http.go:30`](https://github.com/acme/example/pull/1#discussion_r1002)

<sub>Reviews (2) · reviewed sha-2 · 4 changed files</sub>

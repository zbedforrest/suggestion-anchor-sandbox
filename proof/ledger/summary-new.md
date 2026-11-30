<!-- prism:summary:v1 -->
### PRism review: merge confidence 4/5
Minor findings worth a look before merge.

**Since last review:** 1 new · 0 still open · 1 fixed

- **[MEDIUM]** New pagination cursor is not URL-encoded, so cursors containing + are corrupted — [`list.go:40`](https://github.com/acme/example/pull/1#discussion_r1004)

<details><summary>1 fixed since last review</summary>

- **[MEDIUM]** Cache key ignores the tenant, so one tenant can read another tenant's cached entries — [`key.go:20`](https://github.com/acme/example/pull/1#discussion_r1001)
</details>

<sub>Reviews (2) · reviewed sha-2 · 4 changed files</sub>

# LifeAstroAPI MCP 1.4.0

The `chart_kundli_facts` tool can return complete divisional charts in one request.

- Pass `include: "varga_charts"` and `vargas: "D9,D10"`.
- Use `reference: "moon"`, `"sun"`, or `"karakamsha"` to choose how houses are counted. The default is `"lagna"`.
- Name `varga_charts` explicitly. Using `include: "all"` alone keeps the existing response.

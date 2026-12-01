{{- $base := absURL "" -}}
# {{ .Title }}

{{ replaceRE ` \{id="[^"]*"\}` "" .RawContent | replaceRE `\]\(site:` (printf "](%s" $base) | replaceRE `\]\(#` (printf "](%s#" .Permalink) }}

---
Source: {{ .Permalink }}

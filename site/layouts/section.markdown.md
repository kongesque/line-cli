{{- $base := absURL "" -}}
# {{ .Title }}
{{ if strings.TrimSpace .RawContent }}
{{ replaceRE ` \{id="[^"]*"\}` "" .RawContent | replaceRE `\]\(site:` (printf "](%s" $base) | replaceRE `\]\(#` (printf "](%s#" .Permalink) }}
{{- else }}
{{- range $idx, $g := partial "section-groups.html" . }}
{{- if gt $idx 0 }}

## {{ $g.title }}
{{ end }}
{{- range $g.items }}
- [{{ .title }}]({{ .absURL }}){{ with .desc }} — {{ . }}{{ end }}
{{- end }}
{{- end }}
{{ end }}
---
Source: {{ .Permalink }}

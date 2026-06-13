{{/*
Expand the name of the chart.
*/}}
{{- define "maison-adrar-api.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
*/}}
{{- define "maison-adrar-api.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "maison-adrar-api.labels" -}}
helm.sh/chart: {{ include "maison-adrar-api.name" . }}
app.kubernetes.io/name: {{ include "maison-adrar-api.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "maison-adrar-api.selectorLabels" -}}
app.kubernetes.io/name: {{ include "maison-adrar-api.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

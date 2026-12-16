{{/* =====================================================================
   HONEYPOT BAN HANDLER (YAGPDB Companion Custom Command — CC #2)
   Triggered automatically via execCC by the honeypot trigger command.
   Set this custom command's Trigger Type to "None" so users cannot run
   it directly.
   ===================================================================== */}}

{{/* Only run when triggered via execCC with valid execution data */}}
{{ if .ExecData }}
    {{/* Verify a UserID was passed before attempting the ban */}}
    {{ if .ExecData.UserID }}
        {{/* Ban the offending user and log the audit reason */}}
        {{ execAdmin "ban" .ExecData.UserID "Posted in honeypot anti-spam channel" }}
    {{ end }}
{{ end }}
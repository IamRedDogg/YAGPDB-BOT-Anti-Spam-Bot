{{/* =====================================================================
   HONEYPOT ANTI-SPAM TRIGGER (YAGPDB Custom Command)
   Place this in a dedicated honeypot channel that normal members should not
   post in. Any non-staff, non-bot message posted there is deleted, logged
   to a staff channel, and passed to a separate ban custom command.
   ===================================================================== */}}

{{/* --- CONFIGURATION (Replace placeholder IDs with your server's IDs) --- */}}
{{$modRoleID := 11111111111111111}}     {{/* Moderator role ID (exempt from trigger) */}}
{{$cmRoleID := 22222222222222222}}      {{/* Community Manager role ID (exempt) */}}
{{$sicRoleID := 33333333333333333}}     {{/* Second-in-Command / Lead role ID (exempt) */}}
{{$liaisonRoleID := 44444444444444444}} {{/* Liaison / Staff role ID (exempt) */}}
{{$logChannelID := 55555555555555555}}  {{/* Channel ID where ban log embeds are sent */}}
{{$banCCID := 2}}                       {{/* ID of the companion ban custom command */}}

{{/* Check if the sender has any of the exempt staff roles */}}
{{$isStaff := or (hasRoleID $modRoleID) (hasRoleID $cmRoleID) (hasRoleID $sicRoleID) (hasRoleID $liaisonRoleID)}}

{{/* Only run on regular users (ignore staff and bots) */}}
{{ if not (or $isStaff .User.Bot) }}

    {{/* Grab the message text, or use a fallback note if there is no text */}}
    {{$content := .Message.Content}}
    {{ if not $content }}
        {{$content = "[No text content — likely an attachment, embed, or sticker]"}}
    {{ end }}

    {{/* Trim very long messages to 1,000 characters so the log embed stays clean */}}
    {{ if gt (len $content) 1000 }}
        {{$content = printf "%s..." (slice $content 0 1000) }}
    {{ end }}

    {{/* Delete the offending message from the honeypot channel right away */}}
    {{ deleteTrigger 0 }}

    {{/* Build the log embed with offender info, channel, message, and timestamp */}}
    {{$embed := cembed
        "title" "🍯 Honeypot Ban Triggered"
        "color" 10038562
        "fields" (cslice
            (sdict "name" "User" "value" (printf "%s (%d)" .User.Mention .User.ID) "inline" true)
            (sdict "name" "Channel" "value" .Channel.Mention "inline" true)
            (sdict "name" "Message" "value" $content "inline" false)
        )
        "timestamp" currentTime
    }}

    {{/* Send the log embed to the staff log channel */}}
    {{ sendMessage $logChannelID $embed }}

    {{/* Trigger the ban custom command and pass along the offender's User ID */}}
    {{ execCC $banCCID $logChannelID 0 (sdict "UserID" .User.ID) }}
{{ end }}
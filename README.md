# 🍯 YAGPDB Honeypot Anti-Spam Custom Commands

Two lightweight YAGPDB custom commands built for a dedicated **honeypot channel**—a channel regular server members should never post in. Compromised accounts and spam bots frequently blast messages across every visible channel at once, making a locked-down trap channel an easy way to catch and ban them automatically while keeping staff exempt.

---

## How It Works

1. **Staff & Bot Exemption:** Checks whether the message author holds any configured staff role (`$isStaff`) or is a bot (`.User.Bot`). If so, the script ignores the message.
2. **Content Capture & Sanitization:** Grabs `.Message.Content`. If the post contains only an image, embed, or sticker, it substitutes a placeholder label. Messages longer than `1,000` characters are truncated with `...` to prevent log embeds from breaking.
3. **Immediate Cleanup:** Deletes the offending message (`deleteTrigger 0`) so the honeypot channel stays empty.
4. **Audit Log & Ban Execution:** Posts an embed with the offender's mention, ID, channel, message content, and timestamp to `$logChannelID`, then triggers the companion ban custom command (`$banCCID`) passing along the user's ID.

---

## Setup Instructions

### 1. Create Your Honeypot Channel
* Create a text channel (e.g., `#honeypot` or `#do-not-post`) and make it visible to regular members.
* Add a clear channel topic warning legitimate users not to post there.
* Ensure **YAGPDB** has **View Channel**, **Manage Messages**, and **Ban Members** permissions (with its role positioned above regular members).

### 2. Configure the Trigger Custom Command (`CC #1`)
1. Open your server's **YAGPDB Control Panel** → **Core** → **Custom Commands**.
2. Create a new custom command and paste the contents of `honeypot-trigger.gotmpl`.
3. Set **Trigger Type** to **Regex** with `.*` as the trigger pattern.
4. Under **Channel/User Role Restrictions**, restrict the command to **only** run in your honeypot channel.
5. Update the placeholder IDs at the top of the script:

| Variable | Default Placeholder | Description |
| :--- | :--- | :--- |
| `$modRoleID` | `11111111111111111` | Moderator role ID (exempt from trigger) |
| `$cmRoleID` | `22222222222222222` | Community Manager role ID (exempt) |
| `$sicRoleID` | `33333333333333333` | Second-in-Command / Lead role ID (exempt) |
| `$liaisonRoleID` | `44444444444444444` | Liaison / Staff role ID (exempt) |
| `$logChannelID` | `55555555555555555` | Staff channel ID where ban log embeds are sent |
| `$banCCID` | `2` | Custom Command ID of your companion ban script |

*(Tip: Add or remove `(hasRoleID ...)` checks inside `$isStaff` to match your server's exact staff role setup.)*

### 3. Configure the Companion Ban Command (`CC #2`)
1. Create a second custom command in **YAGPDB** (`ban-handler.gotmpl`).
2. Set **Trigger Type** to **None** so members cannot trigger it directly in chat.
3. Confirm its Custom Command ID matches `$banCCID` in `CC #1` (defaults to `2` on a fresh server with no prior custom commands).

```gotmpl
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
```
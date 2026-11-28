# Strings that would break Mermaid or Markdown if passed through raw.
require ["fileinto", "foreverypart", "mime"];

if header :contains "Subject" ["\"quoted\"", "a|b", "#35; entity", "`tick`", "<script>alert(1)</script>"] {
    fileinto "x\"] --> evil[\"";
}

# Mermaid applies a %%{...}%% directive found anywhere in a diagram, and turns
# single quotes into double quotes first, so this one must stay escaped. Keep
# it the only directive-shaped string here: an invalid directive elsewhere in
# the diagram makes Mermaid drop all of them, which would hide a regression.
if header :is "X-Theme" "%%{init: {'theme':'forest'}}%%" {
    addflag "themed";
}

if header :is "X-Arrow" "a --> b" {
    fileinto text:
click n0 call alert()
style n0 fill:#f00
--> n9
.
;
}

if address :is "to" ["u01@example.com", "u02@example.com", "u03@example.com", "u04@example.com",
    "u05@example.com", "u06@example.com", "u07@example.com", "u08@example.com", "u09@example.com",
    "u10@example.com", "u11@example.com", "u12@example.com", "u13@example.com", "u14@example.com",
    "u15@example.com", "u16@example.com", "u17@example.com", "u18@example.com", "u19@example.com",
    "u20@example.com", "u21@example.com", "u22@example.com", "u23@example.com", "u24@example.com",
    "u25@example.com", "u26@example.com", "u27@example.com", "u28@example.com", "u29@example.com",
    "u30@example.com", "u31@example.com", "u32@example.com", "u33@example.com", "u34@example.com",
    "u35@example.com", "u36@example.com", "u37@example.com", "u38@example.com", "u39@example.com",
    "u40@example.com", "u41@example.com", "u42@example.com", "u43@example.com", "u44@example.com",
    "u45@example.com", "u46@example.com", "u47@example.com", "u48@example.com", "u49@example.com",
    "u50@example.com"] {
    redirect "list|pipe@example.com";
}

foreverypart {
    if header :mime :contains "Content-Type" "application/x-msdownload" {
        discard;
        break;
    }
}

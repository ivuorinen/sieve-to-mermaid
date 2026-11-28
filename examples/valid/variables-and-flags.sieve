require ["variables", "imap4flags", "fileinto"];

# "[bug] Crash on start" is filed under Projects/bug and flagged.
if header :matches "Subject" "[*] *" {
    set :lower "tag" "${1}";
    if string :is "${tag}" ["bug", "feature"] {
        setflag "$Tracked";
        fileinto "Projects/${tag}";
    }
}
if hasflag :contains "$Tracked" {
    removeflag "\\Seen";
}

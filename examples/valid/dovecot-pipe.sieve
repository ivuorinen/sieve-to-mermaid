require ["vnd.dovecot.pipe", "copy"];

# Calendar invitations go to a local program; the message stays here too.
if header :contains "Content-Type" "text/calendar" {
    pipe :copy "import-ics" ["--calendar", "personal"];
}

# Mail for the ticket system goes to its intake script only.
if address :is "to" "support@example.com" {
    pipe "ticket-intake";
}

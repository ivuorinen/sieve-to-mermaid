require ["copy", "envelope"];

# Accounting gets invoices; a copy stays here.
if envelope :all :is "to" "invoices@example.com" {
    redirect :copy "accounting@example.com";
}

# Mail to the retired address goes to the new one and nowhere else.
if address :is "to" "old-me@example.org" {
    redirect "me@example.com";
    stop;
}

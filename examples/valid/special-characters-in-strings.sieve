require ["fileinto"];

# Strings that would break out of a Mermaid label or a Markdown line if they
# were copied in unescaped.
if header :contains "Subject" "say \"hi\" & <b>bye</b> | 100% #1 `code` ; [x] {y}" {
    fileinto "Odd/Quotes & Markup";
} elsif header :contains "Subject" "%%{init: {'theme': 'forest'}}%%" {
    fileinto "Odd/Directive";
} elsif header :contains "Subject" ["Grüße", "日本語", "😀 emoji", "tab	here"] {
    fileinto "Odd/Unicode";
} elsif header :contains "Subject" "a line
break inside a quoted string" {
    fileinto "Odd/Multi
Line";
} elsif header :is "To" ["a@example.com", "b@example.com", "c@example.com", "d@example.com", "e@example.com"] {
    fileinto "This mailbox name is much longer than forty characters and gets cut";
} elsif header :contains "Subject" "end" {
    fileinto "end";
}

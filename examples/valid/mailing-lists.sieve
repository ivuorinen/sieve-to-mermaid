require ["fileinto", "mailbox"];

# One folder per list, created on first use.
if header :contains "List-Id" "<dev.lists.example.org>" {
    fileinto :create "Lists/dev";
} elsif header :contains "List-Id" "<announce.lists.example.org>" {
    fileinto :create "Lists/announce";
} elsif anyof (exists "List-Unsubscribe", header :is "Precedence" ["list", "bulk"]) {
    fileinto :create "Lists/other";
}

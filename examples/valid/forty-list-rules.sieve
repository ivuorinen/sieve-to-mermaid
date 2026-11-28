require ["fileinto", "mailbox"];

# Forty list rules in one elsif chain, as a generated filter might contain.
if header :contains "List-Id" "<list01.lists.example.org>" {
    fileinto :create "Lists/list01";
} elsif header :contains "List-Id" "<list02.lists.example.org>" {
    fileinto :create "Lists/list02";
} elsif header :contains "List-Id" "<list03.lists.example.org>" {
    fileinto :create "Lists/list03";
} elsif header :contains "List-Id" "<list04.lists.example.org>" {
    fileinto :create "Lists/list04";
} elsif header :contains "List-Id" "<list05.lists.example.org>" {
    fileinto :create "Lists/list05";
} elsif header :contains "List-Id" "<list06.lists.example.org>" {
    fileinto :create "Lists/list06";
} elsif header :contains "List-Id" "<list07.lists.example.org>" {
    fileinto :create "Lists/list07";
} elsif header :contains "List-Id" "<list08.lists.example.org>" {
    fileinto :create "Lists/list08";
} elsif header :contains "List-Id" "<list09.lists.example.org>" {
    fileinto :create "Lists/list09";
} elsif header :contains "List-Id" "<list10.lists.example.org>" {
    fileinto :create "Lists/list10";
} elsif header :contains "List-Id" "<list11.lists.example.org>" {
    fileinto :create "Lists/list11";
} elsif header :contains "List-Id" "<list12.lists.example.org>" {
    fileinto :create "Lists/list12";
} elsif header :contains "List-Id" "<list13.lists.example.org>" {
    fileinto :create "Lists/list13";
} elsif header :contains "List-Id" "<list14.lists.example.org>" {
    fileinto :create "Lists/list14";
} elsif header :contains "List-Id" "<list15.lists.example.org>" {
    fileinto :create "Lists/list15";
} elsif header :contains "List-Id" "<list16.lists.example.org>" {
    fileinto :create "Lists/list16";
} elsif header :contains "List-Id" "<list17.lists.example.org>" {
    fileinto :create "Lists/list17";
} elsif header :contains "List-Id" "<list18.lists.example.org>" {
    fileinto :create "Lists/list18";
} elsif header :contains "List-Id" "<list19.lists.example.org>" {
    fileinto :create "Lists/list19";
} elsif header :contains "List-Id" "<list20.lists.example.org>" {
    fileinto :create "Lists/list20";
} elsif header :contains "List-Id" "<list21.lists.example.org>" {
    fileinto :create "Lists/list21";
} elsif header :contains "List-Id" "<list22.lists.example.org>" {
    fileinto :create "Lists/list22";
} elsif header :contains "List-Id" "<list23.lists.example.org>" {
    fileinto :create "Lists/list23";
} elsif header :contains "List-Id" "<list24.lists.example.org>" {
    fileinto :create "Lists/list24";
} elsif header :contains "List-Id" "<list25.lists.example.org>" {
    fileinto :create "Lists/list25";
} elsif header :contains "List-Id" "<list26.lists.example.org>" {
    fileinto :create "Lists/list26";
} elsif header :contains "List-Id" "<list27.lists.example.org>" {
    fileinto :create "Lists/list27";
} elsif header :contains "List-Id" "<list28.lists.example.org>" {
    fileinto :create "Lists/list28";
} elsif header :contains "List-Id" "<list29.lists.example.org>" {
    fileinto :create "Lists/list29";
} elsif header :contains "List-Id" "<list30.lists.example.org>" {
    fileinto :create "Lists/list30";
} elsif header :contains "List-Id" "<list31.lists.example.org>" {
    fileinto :create "Lists/list31";
} elsif header :contains "List-Id" "<list32.lists.example.org>" {
    fileinto :create "Lists/list32";
} elsif header :contains "List-Id" "<list33.lists.example.org>" {
    fileinto :create "Lists/list33";
} elsif header :contains "List-Id" "<list34.lists.example.org>" {
    fileinto :create "Lists/list34";
} elsif header :contains "List-Id" "<list35.lists.example.org>" {
    fileinto :create "Lists/list35";
} elsif header :contains "List-Id" "<list36.lists.example.org>" {
    fileinto :create "Lists/list36";
} elsif header :contains "List-Id" "<list37.lists.example.org>" {
    fileinto :create "Lists/list37";
} elsif header :contains "List-Id" "<list38.lists.example.org>" {
    fileinto :create "Lists/list38";
} elsif header :contains "List-Id" "<list39.lists.example.org>" {
    fileinto :create "Lists/list39";
} elsif header :contains "List-Id" "<list40.lists.example.org>" {
    fileinto :create "Lists/list40";
}

# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/special-characters-in-strings.sieve"])
  d0[("Odd/Quotes #amp; Markup")]
  s0 -->|"fileinto"| d0
  d1[("Odd/Directive")]
  s0 -->|"fileinto"| d1
  d2[("Odd/Unicode")]
  s0 -->|"fileinto"| d2
  d3[("Odd/Multi Line")]
  s0 -->|"fileinto"| d3
  d4[("This mailbox name is much longer than fo…")]
  s0 -->|"fileinto"| d4
  d5[("end")]
  s0 -->|"fileinto"| d5
  d6[("INBOX")]
  s0 -->|"implicit keep"| d6
```

## examples/valid/special\-characters\-in\-strings\.sieve

- Requires: fileinto
- Destinations: fileinto Odd/Quotes \& Markup, fileinto Odd/Directive, fileinto Odd/Unicode, fileinto Odd/Multi Line, fileinto This mailbox name is much longer than forty characters and gets cut, fileinto end, implicit keep INBOX

```mermaid
flowchart TD
  n0(["examples/valid/special-characters-in-strings.sieve"])
  n1{"header :contains #quot;Subject#quot; #quot;say #quot;hi#quot; #amp; #lt;b#gt;bye#lt;/b#gt; #124; 100#37; #35;1 #96;code#96; ;…#quot;"}
  n0 --> n1
  n2["fileinto #quot;Odd/Quotes #amp; Markup#quot;"]
  n1 -->|"yes"| n2
  n3{"header :contains #quot;Subject#quot; #quot;#37;#37;{init: {'theme': 'forest'}}#37;#37;#quot;"}
  n1 -->|"no"| n3
  n4["fileinto #quot;Odd/Directive#quot;"]
  n3 -->|"yes"| n4
  n5{"header :contains #quot;Subject#quot; [#quot;Grüße#quot;, #quot;日本語#quot;, #quot;😀 emoji#quot;, +1 more]"}
  n3 -->|"no"| n5
  n6["fileinto #quot;Odd/Unicode#quot;"]
  n5 -->|"yes"| n6
  n7{"header :contains #quot;Subject#quot; #quot;a line break inside a quoted string#quot;"}
  n5 -->|"no"| n7
  n8["fileinto #quot;Odd/Multi Line#quot;"]
  n7 -->|"yes"| n8
  n9{"header :is #quot;To#quot; [#quot;a@example.com#quot;, #quot;b@example.com#quot;, #quot;c@example.com#quot;, +2 more]"}
  n7 -->|"no"| n9
  n10["fileinto #quot;This mailbox name is much longer than fo…#quot;"]
  n9 -->|"yes"| n10
  n11{"header :contains #quot;Subject#quot; #quot;end#quot;"}
  n9 -->|"no"| n11
  n12["fileinto #quot;end#quot;"]
  n11 -->|"yes"| n12
  n13(["end: implicit keep → INBOX unless keep, fileinto, redirect, pipe, discard or reject ran"])
  n2 --> n13
  n4 --> n13
  n6 --> n13
  n8 --> n13
  n10 --> n13
  n12 --> n13
  n11 -->|"no"| n13
```

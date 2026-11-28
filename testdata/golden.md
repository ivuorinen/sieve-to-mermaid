# Sieve rules

Scripts: 3

## Overview

```mermaid
flowchart LR
  s0(["testdata/basic.sieve"])
  d0[("Lists/dev")]
  s0 -->|"fileinto"| d0
  d1[("Junk")]
  s0 -->|"fileinto"| d1
  d2>"phone@example.net"]
  s0 -->|"redirect"| d2
  d3[["pipe archive-invoices"]]
  s0 -->|"pipe"| d3
  d4[("Finance")]
  s0 -->|"fileinto"| d4
  d5>"vacation reply"]
  s0 -->|"vacation"| d5
  d6(["discard"])
  s0 -->|"discard"| d6
  d7[("INBOX")]
  s0 -->|"implicit keep"| d7
  s2(["testdata/hostile.sieve"])
  d8[("x#quot;] --#gt; evil[#quot;")]
  s2 -->|"fileinto"| d8
  d9[("click n0 call alert() style n0 fill:#35;f00…")]
  s2 -->|"fileinto"| d9
  d10>"list#124;pipe@example.com"]
  s2 -->|"redirect"| d10
  s2 -->|"discard"| d6
  s2 -->|"implicit keep"| d7
```

## testdata/basic\.sieve

- Requires: fileinto, envelope, vacation, vnd\.dovecot\.pipe, copy, imap4flags
- Destinations: fileinto Lists/dev, fileinto Junk, redirect phone@example\.net, pipe archive\-invoices, fileinto Finance, vacation, discard, implicit keep INBOX

```mermaid
flowchart TD
  n0(["testdata/basic.sieve"])
  n1{"header :contains #quot;List-Id#quot; #quot;#lt;dev.lists.example.org#gt;#quot;"}
  n0 --> n1
  n2["fileinto #quot;Lists/dev#quot;"]
  n1 -->|"yes"| n2
  n3["stop"]
  n2 --> n3
  n4{"anyof(header :contains #quot;X-Spam-Flag#quot; #quot;YES#quot;,<br>allof(size :over 500K,<br>not exists #quot;X-Trusted#quot;))"}
  n1 -->|"no"| n4
  n5["fileinto #quot;Junk#quot;"]
  n4 -->|"yes"| n5
  n6["stop"]
  n5 --> n6
  n7{"envelope :is #quot;from#quot; [#quot;boss@example.com#quot;, #quot;ceo@example.com#quot;]"}
  n4 -->|"no"| n7
  n8["addflag #quot;\Flagged#quot;"]
  n7 -->|"yes"| n8
  n9["redirect :copy #quot;phone@example.net#quot;"]
  n8 --> n9
  n10{"header :matches #quot;Subject#quot; #quot;*invoice*#quot;"}
  n7 -->|"no"| n10
  n11["pipe :copy #quot;archive-invoices#quot;"]
  n10 -->|"yes"| n11
  n12["fileinto #quot;Finance#quot;"]
  n11 --> n12
  n13["vacation :days 7 :subject #quot;Out of office#quot; #quot;I am away until Monday. .Lines starting …#quot;"]
  n10 -->|"no"| n13
  n14{"header :is #quot;X-Bounce#quot; #quot;yes#quot;"}
  n9 --> n14
  n12 --> n14
  n13 --> n14
  n15["discard"]
  n14 -->|"yes"| n15
  n16(["end: implicit keep → INBOX unless keep, fileinto, redirect, pipe, discard or reject ran"])
  n3 --> n16
  n6 --> n16
  n15 --> n16
  n14 -->|"no"| n16
```

## testdata/broken\.sieve

Parse error: 3:1: expected ";" or "\{", got "\}"

## testdata/hostile\.sieve

- Requires: fileinto, foreverypart, mime
- Destinations: fileinto x"\] \-\-\> evil\[", fileinto click n0 call alert\(\) style n0 fill:\#f00 \-\-\> n9 , redirect list\|pipe@example\.com, discard, implicit keep INBOX

```mermaid
flowchart TD
  n0(["testdata/hostile.sieve"])
  n1{"header :contains #quot;Subject#quot; [#quot;#quot;quoted#quot;#quot;, #quot;a#124;b#quot;, #quot;#35;35; entity#quot;, +2 more]"}
  n0 --> n1
  n2["fileinto #quot;x#quot;] --#gt; evil[#quot;#quot;"]
  n1 -->|"yes"| n2
  n3{"header :is #quot;X-Theme#quot; #quot;#37;#37;{init: {'theme':'forest'}}#37;#37;#quot;"}
  n2 --> n3
  n1 -->|"no"| n3
  n4["addflag #quot;themed#quot;"]
  n3 -->|"yes"| n4
  n5{"header :is #quot;X-Arrow#quot; #quot;a --#gt; b#quot;"}
  n4 --> n5
  n3 -->|"no"| n5
  n6["fileinto #quot;click n0 call alert() style n0 fill:#35;f00…#quot;"]
  n5 -->|"yes"| n6
  n7{"address :is #quot;to#quot; [#quot;u01@example.com#quot;, #quot;u02@example.com#quot;, #quot;u03@example.com#quot;, +47 more]"}
  n6 --> n7
  n5 -->|"no"| n7
  n8["redirect #quot;list#124;pipe@example.com#quot;"]
  n7 -->|"yes"| n8
  n9["foreverypart"]
  n8 --> n9
  n7 -->|"no"| n9
  n10{"header :mime :contains #quot;Content-Type#quot; #quot;application/x-msdownload#quot;"}
  n9 -->|"each"| n10
  n11["discard"]
  n10 -->|"yes"| n11
  n12["break"]
  n11 --> n12
  n13(["end: implicit keep → INBOX unless keep, fileinto, redirect, pipe, discard or reject ran"])
  n12 --> n13
  n10 -->|"no"| n13
  n9 -->|"done"| n13
```

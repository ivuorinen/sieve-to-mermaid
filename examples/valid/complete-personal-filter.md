# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/complete-personal-filter.sieve"])
  d0(["discard"])
  s0 -->|"discard"| d0
  d1(["reject"])
  s0 -->|"ereject"| d1
  d2[("Junk")]
  s0 -->|"fileinto"| d2
  d3[("INBOX")]
  s0 -->|"keep"| d3
  d4[("Work/After hours")]
  s0 -->|"fileinto"| d4
  d5[("Work")]
  s0 -->|"fileinto"| d5
  d6[("Newsletters")]
  s0 -->|"fileinto"| d6
  d7>"vacation reply"]
  s0 -->|"vacation"| d7
  d8>"archive@example.com"]
  s0 -->|"redirect"| d8
  s0 -->|"implicit keep"| d3
```

## examples/valid/complete\-personal\-filter\.sieve

- Requires: fileinto, mailbox, envelope, imap4flags, variables, relational, comparator\-i;ascii\-numeric, body, date, enotify, ereject, vacation, copy
- Destinations: discard, ereject, fileinto Junk, keep INBOX, fileinto Work/After hours, fileinto Work, fileinto Newsletters, vacation, redirect archive@example\.com, implicit keep INBOX

```mermaid
flowchart TD
  n0(["examples/valid/complete-personal-filter.sieve"])
  n1{"header :contains #quot;X-Loop#quot; #quot;me@example.com#quot;"}
  n0 --> n1
  n2["discard"]
  n1 -->|"yes"| n2
  n3["stop"]
  n2 --> n3
  n4{"address :domain :is #quot;from#quot; [#quot;spam.example#quot;, #quot;junk.example#quot;]"}
  n1 -->|"no"| n4
  n5["ereject #quot;Mail from your domain is not accepted.#quot;"]
  n4 -->|"yes"| n5
  n6["stop"]
  n5 --> n6
  n7{"header :value #quot;ge#quot; :comparator #quot;i;ascii-numeric#quot; #quot;X-Spam-Score#quot; #quot;10#quot;"}
  n4 -->|"no"| n7
  n8["discard"]
  n7 -->|"yes"| n8
  n9["stop"]
  n8 --> n9
  n10{"header :value #quot;ge#quot; :comparator #quot;i;ascii-numeric#quot; #quot;X-Spam-Score#quot; #quot;5#quot;"}
  n7 -->|"no"| n10
  n11["fileinto :create #quot;Junk#quot;"]
  n10 -->|"yes"| n11
  n12["stop"]
  n11 --> n12
  n13{"address :matches #quot;from#quot; #quot;*#quot;"}
  n10 -->|"no"| n13
  n14["set #quot;sender#quot; #quot;${1}#quot;"]
  n13 -->|"yes"| n14
  n15{"address :is #quot;from#quot; [#quot;mom@example.org#quot;, #quot;dad@example.org#quot;]"}
  n14 --> n15
  n13 -->|"no"| n15
  n16["addflag #quot;\Flagged#quot;"]
  n15 -->|"yes"| n16
  n17["notify :importance #quot;1#quot; :message #quot;Family: ${sender}#quot; #quot;mailto:me+alerts@example.com#quot;"]
  n16 --> n17
  n18["keep"]
  n17 --> n18
  n19{"address :domain :is #quot;from#quot; #quot;work.example.com#quot;"}
  n15 -->|"no"| n19
  n20{"currentdate :value #quot;ge#quot; :comparator #quot;i;ascii-numeric#quot; #quot;hour#quot; #quot;18#quot;"}
  n19 -->|"yes"| n20
  n21["fileinto :create #quot;Work/After hours#quot;"]
  n20 -->|"yes"| n21
  n22["fileinto :create #quot;Work#quot;"]
  n20 -->|"no"| n22
  n23{"allof(exists #quot;List-Unsubscribe#quot;,<br>body :text :contains #quot;unsubscribe#quot;)"}
  n18 --> n23
  n21 --> n23
  n22 --> n23
  n19 -->|"no"| n23
  n24["fileinto :create #quot;Newsletters#quot;"]
  n23 -->|"yes"| n24
  n25["stop"]
  n24 --> n25
  n26{"not header :contains #quot;Precedence#quot; [#quot;bulk#quot;, #quot;list#quot;, #quot;junk#quot;]"}
  n23 -->|"no"| n26
  n27["vacation :days 3 :subject #quot;Away#quot; #quot;I will reply when I am back.#quot;"]
  n26 -->|"yes"| n27
  n28["redirect :copy #quot;archive@example.com#quot;"]
  n27 --> n28
  n26 -->|"no"| n28
  n29(["end: implicit keep → INBOX unless keep, fileinto, redirect, pipe, discard or reject ran"])
  n3 --> n29
  n6 --> n29
  n9 --> n29
  n12 --> n29
  n25 --> n29
  n28 --> n29
```

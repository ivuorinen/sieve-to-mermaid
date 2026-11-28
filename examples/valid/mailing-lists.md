# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/mailing-lists.sieve"])
  d0[("Lists/dev")]
  s0 -->|"fileinto"| d0
  d1[("Lists/announce")]
  s0 -->|"fileinto"| d1
  d2[("Lists/other")]
  s0 -->|"fileinto"| d2
  d3[("INBOX")]
  s0 -->|"implicit keep"| d3
```

## examples/valid/mailing\-lists\.sieve

- Requires: fileinto, mailbox
- Destinations: fileinto Lists/dev, fileinto Lists/announce, fileinto Lists/other, implicit keep INBOX

```mermaid
flowchart TD
  n0(["examples/valid/mailing-lists.sieve"])
  n1{"header :contains #quot;List-Id#quot; #quot;#lt;dev.lists.example.org#gt;#quot;"}
  n0 --> n1
  n2["fileinto :create #quot;Lists/dev#quot;"]
  n1 -->|"yes"| n2
  n3{"header :contains #quot;List-Id#quot; #quot;#lt;announce.lists.example.org#gt;#quot;"}
  n1 -->|"no"| n3
  n4["fileinto :create #quot;Lists/announce#quot;"]
  n3 -->|"yes"| n4
  n5{"anyof(exists #quot;List-Unsubscribe#quot;,<br>header :is #quot;Precedence#quot; [#quot;list#quot;, #quot;bulk#quot;])"}
  n3 -->|"no"| n5
  n6["fileinto :create #quot;Lists/other#quot;"]
  n5 -->|"yes"| n6
  n7(["end: implicit keep → INBOX unless keep, fileinto, redirect, pipe, discard or reject ran"])
  n2 --> n7
  n4 --> n7
  n6 --> n7
  n5 -->|"no"| n7
```

# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/deep-nesting.sieve"])
  d0[("Reports/Weekly")]
  s0 -->|"fileinto"| d0
  d1[("INBOX")]
  s0 -->|"implicit keep"| d1
```

## examples/valid/deep\-nesting\.sieve

- Requires: fileinto
- Destinations: fileinto Reports/Weekly, implicit keep INBOX

```mermaid
flowchart TD
  n0(["examples/valid/deep-nesting.sieve"])
  n1{"exists #quot;From#quot;"}
  n0 --> n1
  n2{"exists #quot;To#quot;"}
  n1 -->|"yes"| n2
  n3{"exists #quot;Subject#quot;"}
  n2 -->|"yes"| n3
  n4{"exists #quot;Date#quot;"}
  n3 -->|"yes"| n4
  n5{"exists #quot;Message-Id#quot;"}
  n4 -->|"yes"| n5
  n6{"not exists #quot;X-Spam-Flag#quot;"}
  n5 -->|"yes"| n6
  n7{"size :under 1M"}
  n6 -->|"yes"| n7
  n8{"header :contains #quot;Subject#quot; #quot;report#quot;"}
  n7 -->|"yes"| n8
  n9{"address :domain :is #quot;from#quot; #quot;example.com#quot;"}
  n8 -->|"yes"| n9
  n10{"header :contains #quot;Subject#quot; #quot;weekly#quot;"}
  n9 -->|"yes"| n10
  n11["fileinto #quot;Reports/Weekly#quot;"]
  n10 -->|"yes"| n11
  n12(["end: implicit keep → INBOX unless keep, fileinto, redirect, pipe, discard or reject ran"])
  n11 --> n12
  n10 -->|"no"| n12
  n9 -->|"no"| n12
  n8 -->|"no"| n12
  n7 -->|"no"| n12
  n6 -->|"no"| n12
  n5 -->|"no"| n12
  n4 -->|"no"| n12
  n3 -->|"no"| n12
  n2 -->|"no"| n12
  n1 -->|"no"| n12
```

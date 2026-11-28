# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/foreverypart-attachments.sieve"])
  d0[("Quarantine")]
  s0 -->|"fileinto"| d0
  d1[("INBOX")]
  s0 -->|"implicit keep"| d1
```

## examples/valid/foreverypart\-attachments\.sieve

- Requires: foreverypart, mime, fileinto
- Destinations: fileinto Quarantine, implicit keep INBOX

```mermaid
flowchart TD
  n0(["examples/valid/foreverypart-attachments.sieve"])
  n1["foreverypart"]
  n0 --> n1
  n2{"header :mime :param #quot;filename#quot; :matches #quot;Content-Disposition#quot; [#quot;*.exe#quot;, #quot;*.scr#quot;, #quot;*.bat#quot;]"}
  n1 -->|"each"| n2
  n3["fileinto #quot;Quarantine#quot;"]
  n2 -->|"yes"| n3
  n4["break"]
  n3 --> n4
  n5(["end: implicit keep → INBOX unless keep, fileinto, redirect, pipe, discard or reject ran"])
  n4 --> n5
  n2 -->|"no"| n5
  n1 -->|"done"| n5
```

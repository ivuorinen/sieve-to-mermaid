# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/file-by-sender.sieve"])
  d0[("Work/Priority")]
  s0 -->|"fileinto"| d0
  d1[("Work")]
  s0 -->|"fileinto"| d1
  d2[("Automated")]
  s0 -->|"fileinto"| d2
  d3[("INBOX")]
  s0 -->|"keep"| d3
```

## examples/valid/file\-by\-sender\.sieve

- Requires: fileinto
- Destinations: fileinto Work/Priority, fileinto Work, fileinto Automated, keep INBOX

```mermaid
flowchart TD
  n0(["examples/valid/file-by-sender.sieve"])
  n1{"address :is #quot;from#quot; #quot;boss@example.com#quot;"}
  n0 --> n1
  n2["fileinto #quot;Work/Priority#quot;"]
  n1 -->|"yes"| n2
  n3{"address :domain :is #quot;from#quot; #quot;example.com#quot;"}
  n1 -->|"no"| n3
  n4["fileinto #quot;Work#quot;"]
  n3 -->|"yes"| n4
  n5{"address :localpart :is #quot;from#quot; [#quot;noreply#quot;, #quot;no-reply#quot;, #quot;donotreply#quot;]"}
  n3 -->|"no"| n5
  n6["fileinto #quot;Automated#quot;"]
  n5 -->|"yes"| n6
  n7["keep"]
  n5 -->|"no"| n7
  n8(["end"])
  n2 --> n8
  n4 --> n8
  n6 --> n8
  n7 --> n8
```

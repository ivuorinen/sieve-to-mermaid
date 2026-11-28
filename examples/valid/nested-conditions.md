# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/nested-conditions.sieve"])
  d0[("Urgent/Internal")]
  s0 -->|"fileinto"| d0
  d1[("Urgent/External")]
  s0 -->|"fileinto"| d1
  d2[("Finance")]
  s0 -->|"fileinto"| d2
  d3[("INBOX")]
  s0 -->|"implicit keep"| d3
```

## examples/valid/nested\-conditions\.sieve

- Requires: fileinto, imap4flags
- Destinations: fileinto Urgent/Internal, fileinto Urgent/External, fileinto Finance, implicit keep INBOX

```mermaid
flowchart TD
  n0(["examples/valid/nested-conditions.sieve"])
  n1{"allof(exists #quot;From#quot;,<br>not exists #quot;X-Mailer#quot;)"}
  n0 --> n1
  n2{"header :matches #quot;Subject#quot; #quot;*[URGENT]*#quot;"}
  n1 -->|"yes"| n2
  n3["addflag #quot;\Flagged#quot;"]
  n2 -->|"yes"| n3
  n4{"address :domain :is #quot;from#quot; [#quot;example.com#quot;, #quot;example.net#quot;]"}
  n3 --> n4
  n5["fileinto #quot;Urgent/Internal#quot;"]
  n4 -->|"yes"| n5
  n6["fileinto #quot;Urgent/External#quot;"]
  n4 -->|"no"| n6
  n7{"header :contains #quot;Subject#quot; #quot;invoice#quot;"}
  n2 -->|"no"| n7
  n8["fileinto #quot;Finance#quot;"]
  n7 -->|"yes"| n8
  n9(["end: implicit keep → INBOX unless keep, fileinto, redirect, pipe, discard or reject ran"])
  n5 --> n9
  n6 --> n9
  n8 --> n9
  n7 -->|"no"| n9
  n1 -->|"no"| n9
```

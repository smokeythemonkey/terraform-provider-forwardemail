# Forward Email Provider

Domain language for terraform-provider-forwardemail: the Forward Email concepts the provider manages and the relationships between them.

## Language

**Domain**:
A custom email domain registered with Forward Email. The top-level container everything else belongs to.
_Avoid_: Account (that is the Forward Email **User** concept)

**Alias**:
An email address on a **Domain** that accepts mail and forwards it to one or more recipients. An **Alias** belongs to exactly one **Domain**.
_Avoid_: Mailbox, forward (as a noun for the address itself)

**Sieve Script**:
A server-side email filtering script (RFC 5228) attached to exactly one **Alias**. An **Alias** can have several **Sieve Scripts**, but at most one is active at a time.
_Avoid_: Filter, rule, mail rule

**Active Script**:
The one **Sieve Script** on an **Alias** that is currently applied to incoming mail. An **Alias** has at most one **Active Script**; activating a different **Sieve Script** replaces it.
_Avoid_: Enabled script, current script

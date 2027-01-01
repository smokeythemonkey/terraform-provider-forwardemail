#!/usr/bin/env bash

# The import ID is "<domain_name>/<alias_name>/<name>"; the alias name may
# itself contain slashes, which are kept intact.
terraform import forwardemail_sieve_script.example stark.com/tony/move_to_jarvis

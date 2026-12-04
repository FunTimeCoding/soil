{% set echo = salt['cmd.run']("bash -c \"grep 'x' \\. \d\"") %}

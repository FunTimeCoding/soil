include:
  - lima

broken_file:
  file.managed:
    - name: {{ set mike = 1 }}
    - source: salt://files/used.conf

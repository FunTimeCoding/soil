include:
  - vanished

stale_configuration:
  file.managed:
    - name: /etc/stale.conf
    - source: salt://stale/stale.conf

stale_gone:
  file.managed:
    - name: /etc/gone.conf
    - source: salt://gone/gone.conf

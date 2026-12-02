keeper_configuration:
  file.managed:
    - name: /etc/keeper.conf
    - source: salt://keeper/keeper.conf

keeper_shared:
  file.managed:
    - name: /etc/shared.conf
    - source: salt://stale/shared.conf

include:
  - bravo
  - lima

alpha_service:
  service.running:
    - name: alpha
    - require:
      - pkg: bravo-package
      - id: charlie_file
      - file: /etc/delta*
      - file: golf_hotel
      - pkg: kilo
      - service: echo_{{ grains['id'] }}
      - pkg: india
      - service: charlie_file

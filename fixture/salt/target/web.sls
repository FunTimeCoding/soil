include:
  - shared
  - role.{{ grains['role'] }}

web_package:
  pkg.installed:
    - name: bravo

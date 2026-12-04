include:
- alpha.compact
- 'bravo.compact'

charlie_package:
  pkg.installed:
  - name: charlie
  - require:
    - pkg: delta

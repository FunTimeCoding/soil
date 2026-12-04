include:
  - loop.one
{% if grains['os'] == 'Debian' %}
  - loop.three
{% endif %}

two_package:
  pkg.installed:
    - name: golf

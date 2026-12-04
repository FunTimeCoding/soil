bravo_package:
  pkg.installed:
    - name: bravo-package

charlie_file:
  file.managed:
    - name: /etc/delta.conf

{% for name in ['hotel'] %}
golf_{{ name }}:
  file.directory:
    - name: /srv/{{ name }}
{% endfor %}

{% include 'oscar.sls' %}

juliet_packages:
  pkg.installed:
    - names:
      - juliet
      - kilo

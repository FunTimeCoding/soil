include:
{% if grains['os'] == 'Ubuntu' %}
  - ubuntu
{% endif %}
{% if grains['oscodename'] == 'jessie' %}
  - jessie
  - old.{{ grains['os'] | lower }}
{% endif %}
  - loop.one
  - dynamic.{{ grains['virtual'] }}

{% if grains['oscodename'] == 'stretch' %}
stretch_package:
  pkg.installed:
    - name: alpha
{% endif %}

{% if grains['os'] in ['Debian', 'Ubuntu'] %}
twin_package:
  pkg.installed:
    - name: mike
{% else %}
twin_package:
  pkg.installed:
    - name: november
{% endif %}

common_package:
  pkg.installed:
    - name: bravo

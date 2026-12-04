{% set release = grains.get('osrelease', '0') | float %}
include:
{% if release >= 11 %}
  - alpha.eleven
{% elif release >= 10 %}
  - alpha.ten
{% endif %}

{% if grains['virtual'] == 'kvm' %}
{% set speed = 'fast' %}
{% else %}
{% set speed = 'slow' %}
{% endif %}
{% if speed == 'fast' %}
bravo_fast:
  pkg.installed:
    - name: bravo
{% endif %}

{% for item in [] %}
{% else %}
{% if grains['os'] == 'Debian' %}
charlie_else:
  pkg.installed:
    - name: charlie
{% endif %}
{% endfor %}

{% set helper = 'plain' %}
{% from 'helpers.jinja' import helper %}
{% if helper == 'plain' %}
delta_shadowed:
  pkg.installed:
    - name: delta
{% endif %}

{% set flags = [] %}
{% do flags.append(1) %}
{% if flags %}
echo_flagged:
  pkg.installed:
    - name: echo
{% endif %}

{% set seen = [] %}
{% for item in ['a'] %}
{% do seen.append(item) %}
{% endfor %}
{% if seen %}
foxtrot_seen:
  pkg.installed:
    - name: foxtrot
{% endif %}

{% for item in [] %}
{{ grains['osrelease'] }}
{% endfor %}

{% set level = 'outer' %}
{% for item in ['a'] %}
{% set level = 'inner' %}
{% endfor %}
{% if level == 'outer' %}
hotel_outer:
  pkg.installed:
    - name: hotel
{% endif %}

{% set tools = 'plain' %}
{% import 'helpers.jinja' as tools %}
{% if tools == 'plain' %}
india_module:
  pkg.installed:
    - name: india
{% endif %}

golf_always:
  pkg.installed:
    - name: golf

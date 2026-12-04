{% set codename = grains['oscodename'] %}
{% set release = grains.get('osrelease', '0') | float %}
include:
{% if codename == 'bookworm' %}
  - alpha.bookworm
{% elif codename == 'bullseye' %}
  - alpha.bullseye
{% else %}
  - alpha.other
{% endif %}
{% if release >= 12 %}
  - bravo.recent
{% endif %}
{% if grains['virtual'] == 'kvm' %}
  - charlie.kvm
{% endif %}

{% if 'proxy' in grains['roles'] %}
{% set role = 'proxy' %}
{% else %}
{% set role = 'plain' %}
{% endif %}
{% if role == 'proxy' %}
delta_proxy:
  pkg.installed:
    - name: delta
{% endif %}

{% if grains['virtual'] == 'kvm' %}
{% set mode = 'guest' %}
{% else %}
{% set mode = 'guest' %}
{% endif %}
{% if mode == 'guest' %}
echo_guest:
  pkg.installed:
    - name: echo
{% endif %}

{% if grains['virtual'] == 'kvm' %}
{% set tier = 'fast' %}
{% endif %}
{% if tier is defined %}
echo_fast:
  pkg.installed:
    - name: echo-fast
{% endif %}

{% for item in [] %}
foxtrot_{{ item }}:
  pkg.installed:
    - name: foxtrot
{% else %}
foxtrot_none:
  pkg.installed:
    - name: foxtrot
{% endfor %}

{% for item in ['one'] %}
{% set inner = item %}
golf_{{ item }}:
  pkg.installed:
    - name: golf
{% endfor %}
{% if inner is defined %}
hotel_leaked:
  pkg.installed:
    - name: hotel
{% endif %}

{% for item in pillar.get('items', []) %}
india_{{ item }}:
  pkg.installed:
    - name: india
{% endfor %}

juliet_always:
  pkg.installed:
    - name: juliet

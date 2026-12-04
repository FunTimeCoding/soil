{% from 'alpha/map.jinja' import bravo with context %}
{% import_yaml 'charlie/delta.yml' as echo %}
{% if grains['os'] == 'Debian' %}
{% include 'foxtrot/' ~ grains['os'] ~ '.sls' %}
{% set golf = 'salt://hotel/india.conf' %}
{% endif %}

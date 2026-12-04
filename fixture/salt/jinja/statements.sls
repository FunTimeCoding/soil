{% from 'alpha/map.jinja' import bravo, charlie as delta with context %}
{% import 'echo/macros.jinja' as foxtrot %}
{% import_yaml 'golf/hotel.yml' as india %}
{% include 'juliet/kilo.sls' ignore missing without context %}
{% include 'lima/mike.sls' %}
{% set lima, mike = november, oscar %}
{% do papa.update({'quebec': 1}) %}
{% macro romeo(sierra, tango='uniform') %}{{ sierra ~ tango }}{% endmacro %}
{% if victor == 'whiskey' %}
xray: {{ yankee }}
{% elif zulu: %}
alpha: 1
{% elif bravo is defined %}
{% else %}
charlie: {{ delta | default('echo') }}
{% endif %}
{% for foxtrot, golf in hotel.items() if golf %}
- {{ foxtrot }}
{% else %}
- india
{% endfor %}

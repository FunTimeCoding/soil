include:
  - alpha.bravo
  {% if pillar['charlie'] is defined %}
  {% if grains['delta'] == 'echo' %}
  - foxtrot.golf
  {% elif grains['delta'] == 'hotel' %}
  - .india
  {% else %}
  - juliet.{{ pillar['charlie'] }}
  {% endif %}
  {% endif %}
  - 'kilo.lima'  # comment
  {% if grains['os'] == 'Debian' -%}
  - papa.quebec
  {%- endif %}

{% if grains['os'] == 'Debian' %}
include:
  - mike.november
{% endif %}

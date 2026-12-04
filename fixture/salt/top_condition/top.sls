base:
  '*':
    - common
  'db12*':
    - release
{% if grains['osrelease'] == '12' %}
  'web1*':
    - current
  'web2*':
    - legacy
{% endif %}

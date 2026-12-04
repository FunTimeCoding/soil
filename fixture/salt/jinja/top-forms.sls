'base':
  '*':
    - common
    - "quoted"
    - prod: shared
  'web1*': current
  "db[0-9]+":
    - database
    - match: pcre
    - prod: replica
{% if grains['os'] == 'Debian' %}
  'G@roles:proxy':
    - proxy
{% else %}
  'G@roles:cache':
    - cache
{% endif %}
prod:
  'worker*':
    - worker

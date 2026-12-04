base:
  '*':
    - common
  'web*':
    - web
  'db[0-9]+':
    - database
    - match: pcre
  'worker?.host.example':
    - worker
  'cache[0-9]+':
    - match: pcre
    - cache
  'roles:cache':
    - match: grain
    - cache
  'G@roles:proxy and web*':
    - proxy
  'virtual:kvm':
    - match: grain
    - virtual

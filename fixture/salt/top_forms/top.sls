base:
  '*':
    - common
    - prod: shared
    - staging: hidden
  'web1*': current
  'db[0-9]+':
    - match: pcre
    - prod: database

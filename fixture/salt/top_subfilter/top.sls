base:
  'web*':
    - common
    - subfilter:
        'G@roles:proxy':
          - proxy

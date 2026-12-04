{% if grains['os'] == 'Debian' %}

  include:
    - alpha.debian

  bravo_file:
    file.managed:
      - name: /etc/bravo
      - require:
        - pkg: charlie

{% else %}
  include:
    - alpha.other
{% endif %}

  echo "delta" || echo "echo":
    cmd.run: []

  'foxtrot':
    pkg.installed: []

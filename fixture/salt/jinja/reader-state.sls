alpha_package:
  pkg.installed:
    - name: alpha
    - require:
      - file: bravo_file
      - sls: charlie.delta
      - echo_service
      - cmd: 'run #1'
    - watch_in:
      - service: foxtrot
    - require_any:
      - cmd: golf

bravo_file:
    file.managed:
        - source: salt://bravo/hotel.conf
        # - source: salt://bravo/commented.conf
        - contents: |
            - sls: not.a.requisite
            salt://not/a/reference
        - onchanges:
            - pkg: alpha_package

{% for name in ['india', 'juliet'] %}
{{ name }}_directory:
  file.directory:
    - name: /srv/{{ name }}
{% endfor %}

{# kilo:
  file.managed:
    - source: salt://kilo/commented.conf #}

orchestrate_lima:
  salt.state:
    - sls:
      - mike.november
      - oscar.papa

{% if grains['os'] == 'Debian' -%}
quebec_package:
  pkg.installed
{%- endif %}

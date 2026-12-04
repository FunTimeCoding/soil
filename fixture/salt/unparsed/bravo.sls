include:
  - charlie

{% with value = 1 %}
bravo_package:
  pkg.installed:
    - name: bravo
{% endwith %}

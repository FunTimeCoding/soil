from __future__ import annotations

DOCUMENTATION = '''
    name: goansibled_jsonl
    short_description: ansible.posix.jsonl, keeping whether a failure was ignored
    description:
        - Writes the events of ansible.posix.jsonl, one JSON line per event.
        - A failed result covered by ignore_errors carries ignored set to true.
    type: stdout
    requirements:
      - Set as stdout in config
      - The ansible.posix collection
    options:
      show_custom_stats:
        name: Show custom stats
        description: 'This adds the custom stats set via the set_stats plugin to the play recap'
        default: False
        env:
          - name: ANSIBLE_SHOW_CUSTOM_STATS
        ini:
          - key: show_custom_stats
            section: defaults
        type: bool
      json_indent:
        name: Use indenting for the JSON output
        description: 'If specified, use this many spaces for indenting in the JSON output. If not specified or <= 0, write to a single line.'
        default: 0
        env:
          - name: ANSIBLE_JSON_INDENT
        ini:
          - key: json_indent
            section: defaults
        type: integer
'''

from ansible_collections.ansible.posix.plugins.callback.jsonl import (
    CallbackModule as JsonlCallback,
)


class CallbackModule(JsonlCallback):
    CALLBACK_VERSION = 2.0
    CALLBACK_TYPE = 'stdout'
    CALLBACK_NAME = 'goansibled_jsonl'

    def _record_task_result(self, event_name, on_info, result, **kwargs):
        if kwargs.get('ignore_errors'):
            on_info = {**on_info, 'ignored': True}

        super()._record_task_result(event_name, on_info, result, **kwargs)

{{ grains['os'] == 'Debian' and not alpha.bravo }}
{{ charlie or delta and echo }}
{{ 'foxtrot' in golf or hotel not in ['india', 'juliet'] }}
{{ kilo | default('lima', true) | float }}
{{ mike is defined and november is not none }}
{{ oscar is sameas papa }}
{{ salt['pillar.get']('quebec:romeo', default=[], *sierra) }}
{{ tango[1:2] ~ uniform[::2] ~ victor[:] }}
{{ whiskey if xray else yankee }}
{{ {'zulu': (1, 2.5), 'alpha': ()} }}
{{ 'bravo' 'charlie' ~ True ~ none ~ -3 }}
{{ delta.0 + echo * 2 // 3 % 4 - foxtrot ** 2 }}
{{ (golf, hotel) }}
{{ [india if juliet else kilo] }}

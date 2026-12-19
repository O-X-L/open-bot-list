from random import randint
from hashlib import md5
from datetime import datetime, timedelta

FIELD_TS = 0
FIELD_DOM = 1
FIELD_CLI = 2
FIELD_STATUS = 3
FIELD_B1 = 4
FIELD_B2 = 5
FIELD_JA4 = 6
FIELD_UA_AND_IL = 7

LOG_TIME_SUBTRACT = timedelta(
    days=1,
    hours=9,
    minutes=3
)

def anonymize_ip(ip: str, ua: str) -> str:
    if 'bot' in ua.lower():
        return ip

    ip = ip.rsplit('.', 1)[0]
    return f'{ip}.{randint(1, 254)}'


with open('/tmp/testdata.csv', 'r') as f_in, open('/tmp/testdata2.csv', 'w') as f_out:
    f_out.write('"timestamp","domain","client_ip","status","fingerprint_ja4","user_agent"\n')
    for line in f_in.readlines():
        fields = line.replace('"', '').split(',', 7)

        # make logs harder to correlate
        timestamp = (datetime.fromisoformat(fields[FIELD_TS]) - LOG_TIME_SUBTRACT).isoformat()

        domain_hash = md5(fields[FIELD_DOM].encode('utf-8')).hexdigest()
        generic_domain = f'{domain_hash[:5]}.test.oxl.app'

        ua, _, _ = fields[FIELD_UA_AND_IL].rsplit(',', 2)

        client_ip = anonymize_ip(ip=fields[FIELD_CLI], ua=ua)

        f_out.write(f'"{timestamp}","{generic_domain}","{client_ip}","{fields[FIELD_STATUS]}","{fields[FIELD_JA4]}","{ua}"' + '\n')


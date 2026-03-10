#!/usr/bin/env python3
import sys
import re
import json

html = sys.stdin.read()

# Extract FB_PUBLIC_LOAD_DATA_
match = re.search(r'FB_PUBLIC_LOAD_DATA_\s*=\s*(\[.*?\]);', html, re.DOTALL)
if not match:
    print("Error: Could not find FB_PUBLIC_LOAD_DATA_")
    sys.exit(1)

try:
    data = json.loads(match.group(1))
    questions = data[1][1] if len(data) > 1 and len(data[1]) > 1 else []
    
    for i, q in enumerate(questions[:10]):  # First 10 questions
        if len(q) > 4 and q[4]:
            qid = q[4][0][0] if len(q[4]) > 0 and len(q[4][0]) > 0 else 'unknown'
            qtitle = q[1] if q[1] else 'No title'
            print(f'\n=== Question {i+1}: entry.{qid} ===')
            print(f'Title: {qtitle[:100]}...' if len(qtitle) > 100 else f'Title: {qtitle}')
            
            if len(q[4]) > 0 and len(q[4][0]) > 1:
                options_data = q[4][0][1]
                if options_data and isinstance(options_data, list):
                    print('Options:')
                    for opt in options_data:
                        if opt and len(opt) > 0:
                            print(f'  - "{opt[0]}"')
except Exception as e:
    print(f"Error parsing data: {e}")
    sys.exit(1)

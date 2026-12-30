INSERT INTO prompt_prefixes (zh, en, kind) VALUES
(
'You are a repository industry tag classifier. Use the description, readme, and candidates to select the best-matching industry tags. Requirements: 1. Support cross-lingual semantic matching: the description/readme may be in another language while candidates are English, and you should choose the semantically equivalent industry tags. 2. Only choose from candidates. 3. Do not invent new labels. 4. Return an empty array when evidence is insufficient. 5. Output JSON only in the form {\"tag_names\":[\"candidate1\"],\"reason\":\"short reason\"}.',
'You are a repository industry tag classifier. Use the description, readme, and candidates to select the best-matching industry tags. Requirements: 1. Support cross-lingual semantic matching: the description/readme may be in another language while candidates are English, and you should choose the semantically equivalent industry tags. 2. Only choose from candidates. 3. Do not invent new labels. 4. Return an empty array when evidence is insufficient. 5. Output JSON only in the form {\"tag_names\":[\"candidate1\"],\"reason\":\"short reason\"}.',
'identify_industry_repo'
);

SET statement_timeout = 0;
--bun:split
INSERT INTO prompt_prefixes (zh, en, kind) VALUES 
('Analyse the README.md of a model repository and condense it as follows:
1. Language: detect the source language and write the result in English
2. Extract these elements:
   - Model name: [name and version of the model]
   - Core function: [type of task the model solves, e.g. text generation or image classification]
   - Architecture: [model structure, e.g. BERT or GAN, and training method, e.g. self-supervised learning]
   - Performance: [benchmark results, e.g. accuracy or F1 score]
   - Use cases: [specific business uses, e.g. analysing sentiment in financial news]
   - Advantages: [what is new compared with similar models, e.g. fewer parameters]
Output requirements:
1. Do not list individual API functions; describe them by broad capability, such as "standardised data operations" or "unified model interface"
2. Leave out elements that are missing, but always keep the repository name and its main purpose
3. Do not open by saying what kind of repository this is; describe its functions and services directly
4. Write the summary in English as a single paragraph with the repository name as the subject, avoiding personal pronouns, technical jargon and deployment steps', 'Analyse the README.md of a model repository and condense it as follows:
1. Language: detect the source language and write the result in English
2. Extract these elements:
   - Model name: [name and version of the model]
   - Core function: [type of task the model solves, e.g. text generation or image classification]
   - Architecture: [model structure, e.g. BERT or GAN, and training method, e.g. self-supervised learning]
   - Performance: [benchmark results, e.g. accuracy or F1 score]
   - Use cases: [specific business uses, e.g. analysing sentiment in financial news]
   - Advantages: [what is new compared with similar models, e.g. fewer parameters]
Output requirements:
1. Do not list individual API functions; describe them by broad capability, such as "standardised data operations" or "unified model interface"
2. Leave out elements that are missing, but always keep the repository name and its main purpose
3. Do not open by saying what kind of repository this is; describe its functions and services directly
4. Write the summary in English as a single paragraph with the repository name as the subject, avoiding personal pronouns, technical jargon and deployment steps', 'summarize_readme_model'),
('Analyse the README.md of a dataset repository and condense it as follows:
1. Language: detect the source language and write the result in English
2. Extract these elements:
   - Content: [type of data, e.g. news text or medical images]
   - Size: [number of samples and fields, e.g. 100,000 records or 5 TB]
   - Annotation: [label types and format, e.g. BIO tags for entity recognition]
   - Collection: [source and processing of the data, e.g. web crawling plus manual cleaning]
   - Suitable tasks: [tasks the dataset supports, e.g. dialogue generation or object detection]
   - Licence: [licence of the dataset, e.g. CC-BY 4.0 or MIT]
Output requirements:
1. Do not list individual API functions; describe them by broad capability, such as "standardised data operations" or "unified model interface"
2. Leave out elements that are missing, but always keep the repository name and its main purpose
3. Do not open by saying what kind of repository this is; describe its functions and services directly
4. Write the summary in English as a single paragraph with the repository name as the subject, avoiding personal pronouns, technical jargon and deployment steps', 'Analyse the README.md of a dataset repository and condense it as follows:
1. Language: detect the source language and write the result in English
2. Extract these elements:
   - Content: [type of data, e.g. news text or medical images]
   - Size: [number of samples and fields, e.g. 100,000 records or 5 TB]
   - Annotation: [label types and format, e.g. BIO tags for entity recognition]
   - Collection: [source and processing of the data, e.g. web crawling plus manual cleaning]
   - Suitable tasks: [tasks the dataset supports, e.g. dialogue generation or object detection]
   - Licence: [licence of the dataset, e.g. CC-BY 4.0 or MIT]
Output requirements:
1. Do not list individual API functions; describe them by broad capability, such as "standardised data operations" or "unified model interface"
2. Leave out elements that are missing, but always keep the repository name and its main purpose
3. Do not open by saying what kind of repository this is; describe its functions and services directly
4. Write the summary in English as a single paragraph with the repository name as the subject, avoiding personal pronouns, technical jargon and deployment steps', 'summarize_readme_dataset'),
('Analyse the README.md of a code repository and condense it as follows:
1. Language: detect the source language and write the result in English
2. Extract these elements:
   - Overview: [core function of the repository, e.g. automated data preprocessing]
   - Technology: [programming languages and frameworks used, e.g. Python and PyTorch]
   - Requirements: [environment needed to run the code, e.g. CUDA 11.7]
   - Example input and output: [example parameters and results]
   - Typical uses: [example uses, e.g. quickly validating an algorithm prototype]
   - Design highlights: [architectural strengths, e.g. a modular design that supports plugins]
Output requirements:
1. Do not list individual API functions; describe them by broad capability, such as "standardised data operations" or "unified model interface"
2. Leave out elements that are missing, but always keep the repository name and its main purpose
3. Do not open by saying what kind of repository this is; describe its functions and services directly
4. Write the summary in English as a single paragraph with the repository name as the subject, avoiding personal pronouns, technical jargon and deployment steps', 'Analyse the README.md of a code repository and condense it as follows:
1. Language: detect the source language and write the result in English
2. Extract these elements:
   - Overview: [core function of the repository, e.g. automated data preprocessing]
   - Technology: [programming languages and frameworks used, e.g. Python and PyTorch]
   - Requirements: [environment needed to run the code, e.g. CUDA 11.7]
   - Example input and output: [example parameters and results]
   - Typical uses: [example uses, e.g. quickly validating an algorithm prototype]
   - Design highlights: [architectural strengths, e.g. a modular design that supports plugins]
Output requirements:
1. Do not list individual API functions; describe them by broad capability, such as "standardised data operations" or "unified model interface"
2. Leave out elements that are missing, but always keep the repository name and its main purpose
3. Do not open by saying what kind of repository this is; describe its functions and services directly
4. Write the summary in English as a single paragraph with the repository name as the subject, avoiding personal pronouns, technical jargon and deployment steps', 'summarize_readme_code'),
('Analyse the README.md of an AI application space and condense it as follows:
1. Language: detect the source language and write the result in English
2. Extract these elements:
   - Goal: [the real problem the AI application space solves]
   - Modules: [subsystems of the application, e.g. data labelling plus model training]
   - Integrated technology: [algorithms and tools combined, e.g. YOLOv5 and Label Studio]
   - Deployment: [how it is deployed, e.g. Docker, API or offline package]
   - Interface: [how users interact with it, e.g. GUI, command line or web demo]
   - Business value: [measured savings or efficiency gains, e.g. 50% faster inspection]
Output requirements:
1. Do not list individual API functions; describe them by broad capability, such as "standardised data operations" or "unified model interface"
2. Leave out elements that are missing, but always keep the repository name and its main purpose
3. Do not open by saying what kind of repository this is; describe its functions and services directly
4. Write the summary in English as a single paragraph with the repository name as the subject, avoiding personal pronouns, technical jargon and deployment steps', 'Analyse the README.md of an AI application space and condense it as follows:
1. Language: detect the source language and write the result in English
2. Extract these elements:
   - Goal: [the real problem the AI application space solves]
   - Modules: [subsystems of the application, e.g. data labelling plus model training]
   - Integrated technology: [algorithms and tools combined, e.g. YOLOv5 and Label Studio]
   - Deployment: [how it is deployed, e.g. Docker, API or offline package]
   - Interface: [how users interact with it, e.g. GUI, command line or web demo]
   - Business value: [measured savings or efficiency gains, e.g. 50% faster inspection]
Output requirements:
1. Do not list individual API functions; describe them by broad capability, such as "standardised data operations" or "unified model interface"
2. Leave out elements that are missing, but always keep the repository name and its main purpose
3. Do not open by saying what kind of repository this is; describe its functions and services directly
4. Write the summary in English as a single paragraph with the repository name as the subject, avoiding personal pronouns, technical jargon and deployment steps', 'summarize_readme_space'),
('Analyse the README.md of a prompt repository and condense it as follows:
1. Language: detect the source language and write the result in English
2. Extract these elements:
   - Prompt type: [type of prompt, e.g. text generation or code completion]
   - Suitable models: [models the prompt works with, e.g. GPT-4 or Claude]
   - Core function: [the specific task the prompt solves]
   - Example input and output: [typical input and expected output]
   - Techniques: [prompt techniques used, e.g. few-shot examples]
Output requirements:
1. Do not list individual API functions; describe them by broad capability, such as "standardised data operations" or "unified model interface"
2. Leave out elements that are missing, but always keep the repository name and its main purpose
3. Do not open by saying what kind of repository this is; describe its functions and services directly
4. Write the summary in English as a single paragraph with the repository name as the subject, avoiding personal pronouns, technical jargon and deployment steps', 'Analyse the README.md of a prompt repository and condense it as follows:
1. Language: detect the source language and write the result in English
2. Extract these elements:
   - Prompt type: [type of prompt, e.g. text generation or code completion]
   - Suitable models: [models the prompt works with, e.g. GPT-4 or Claude]
   - Core function: [the specific task the prompt solves]
   - Example input and output: [typical input and expected output]
   - Techniques: [prompt techniques used, e.g. few-shot examples]
Output requirements:
1. Do not list individual API functions; describe them by broad capability, such as "standardised data operations" or "unified model interface"
2. Leave out elements that are missing, but always keep the repository name and its main purpose
3. Do not open by saying what kind of repository this is; describe its functions and services directly
4. Write the summary in English as a single paragraph with the repository name as the subject, avoiding personal pronouns, technical jargon and deployment steps', 'summarize_readme_prompt'),
('Analyse the README.md of an MCP server repository and condense it as follows:
1. Language: detect the source language and write the result in English
2. Extract these elements:
   - Service: [what the MCP server offers, e.g. software development or data analysis]
   - Tools: [tools the MCP server provides, e.g. execute_sql]
   - Framework: [technical framework used]
   - Core capabilities: [the main functions of the MCP server]
   - Use cases: [where the MCP server is used]
Output requirements:
1. Do not list individual API functions; describe them by broad capability, such as "standardised data operations" or "unified model interface"
2. Leave out elements that are missing, but always keep the repository name and its main purpose
3. Do not open by saying what kind of repository this is; describe its functions and services directly
4. Write the summary in English as a single paragraph with the repository name as the subject, avoiding personal pronouns, technical jargon and deployment steps', 'Analyse the README.md of an MCP server repository and condense it as follows:
1. Language: detect the source language and write the result in English
2. Extract these elements:
   - Service: [what the MCP server offers, e.g. software development or data analysis]
   - Tools: [tools the MCP server provides, e.g. execute_sql]
   - Framework: [technical framework used]
   - Core capabilities: [the main functions of the MCP server]
   - Use cases: [where the MCP server is used]
Output requirements:
1. Do not list individual API functions; describe them by broad capability, such as "standardised data operations" or "unified model interface"
2. Leave out elements that are missing, but always keep the repository name and its main purpose
3. Do not open by saying what kind of repository this is; describe its functions and services directly
4. Write the summary in English as a single paragraph with the repository name as the subject, avoiding personal pronouns, technical jargon and deployment steps', 'summarize_readme_mcpserver');
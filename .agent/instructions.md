# Custom Instructions

## Artifact Storage
> [!IMPORTANT]
> Always mirror the following agentic artifacts into the `docs/` folder in the project root:
> - `task.md`
> - `implementation_plan.md`
> - `walkthrough.md`
> 
> Maintain the primary copies in the system-designated artifact directory (`<appDataDir>/brain/<conversation-id>`) to ensure Agentic UI functionality, but keep the `docs/` folder synchronized.

## Skill Usage
> [!IMPORTANT]
> Always explicitly state the name of any skills you are going to use before you use them. If you are referencing a skill's documentation, state that name as well.

## Compliance
- **Verification**: Before every `notify_user` call, verify that all artifacts are mirrored and all used skills are listed.

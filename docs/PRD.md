# RigIT — Product Requirements Document

Version: 1.0  
Status: Ready for implementation  
Product: Personal Productivity & Knowledge Management System

## 1. Overview

RigIT is a self-hosted personal productivity platform that combines task management, knowledge management, inspiration collection and project organization.

Its purpose is to provide one centralized environment for capturing thoughts, managing work, preserving knowledge and retrieving information.

## 2. Product objectives

- Centralize personal productivity information.
- Reduce friction when capturing ideas.
- Improve task execution and prioritization.
- Preserve technical and personal knowledge.
- Provide reliable long-term information retrieval.
- Maintain complete ownership of user data.

## 3. Core modules

1. Dashboard
2. Task Management
3. Knowledge Management
4. Inspirations
5. Projects
6. Archive
7. Settings

## 4. MVP requirements

### Authentication

- Secure login and logout.
- Persistent sessions.
- Password hashing.
- Protected application routes.
- First-boot setup requires `BOOTSTRAP_*` credentials or a setup token from `SETUP_TOKEN` or the server log.
- API tokens expire and carry scopes such as `read`, `capture:write`, and `write`.

### Tasks

- Create, read, update and delete tasks.
- Status: todo, in_progress, done.
- Priority: low, medium, high, urgent.
- Optional deadline.
- Project association.
- Tags.
- Archiving.

### Knowledge

- Create and edit Markdown notes.
- Save inspirations.
- Save external bookmarks.
- Source URLs.
- Tags and projects.
- Pinning.
- Archiving.

### Projects

- Create and manage projects.
- Project descriptions.
- Active, completed and archived states.
- Associated tasks and knowledge items.

### Dashboard

- Today's tasks.
- Overdue tasks.
- Active projects.
- Recently captured information.
- Quick Capture.

### Today

- A focused Today view for overdue tasks, tasks due today, reminders, active goals, and the journal.
- Today can be the landing page, or the dashboard can be selected in Settings.

### Search

- Search task titles and descriptions.
- Search knowledge titles and content.
- Search files, including extracted text, plus journal entries, reading items, and goals.
- Filter by content type and tags.
- Open the command palette with Ctrl+K or Cmd+K for search, navigation, and quick actions.

### Reminders and calendar

- Reminder emails and an optional daily digest through Njiwa-Mail.
- In-app due reminder banner with snooze and dismiss.
- Tokenized `.ics` subscription links that can be rotated or revoked.

### Portability

- Export notes and inspirations.
- Export tasks and projects.
- JSON and Markdown export.

## 5. Technical stack

| Component | Technology |
| --- | --- |
| Frontend | React + TypeScript |
| Styling | Tailwind CSS |
| Components | shadcn/ui |
| Backend | Go |
| API | REST |
| Database | PostgreSQL |
| SQL generation | sqlc |
| Database driver | pgx |
| Migrations | golang-migrate |
| Authentication | Secure cookie sessions |
| Editor | Markdown |
| Deployment | Docker Compose |
| Reverse proxy | Caddy |

## 6. Database entities

- users
- user_sessions
- projects
- tasks
- knowledge_items
- tags
- task_tags
- knowledge_item_tags

All user-owned resources must enforce ownership checks.

## 7. API namespaces

Base path: `/api/v1`

- `/auth`
- `/tasks`
- `/projects`
- `/knowledge`
- `/tags`
- `/search`
- `/dashboard`
- `/today`
- `/preferences`
- `/calendar.ics`
- `/export`

Use consistent JSON response structures and centralized error handling.

## 8. Non-functional requirements

- Responsive desktop and mobile experience.
- Persistent data storage.
- HTTPS.
- Secure authentication.
- Input validation.
- Database transactions.
- Automated backups of PostgreSQL and uploaded files, with restore confirmation.
- Malware scanning only when `CLAMAV_ENABLED=true`, failing closed if the scanner is unreachable.
- Structured application logging.
- Data export.
- Maintainable modular architecture.

## 9. UI principles

- Minimalist design.
- Fast navigation.
- Low visual complexity.
- Consistent spacing and typography.
- Light and dark themes.
- Desktop sidebar.
- Mobile-friendly navigation.
- Quick Capture accessible throughout the application.

## 10. Development milestones

1. Foundation and authentication.
2. Tasks and projects.
3. Notes and inspirations.
4. Dashboard and search.
5. Responsive PWA and export.
6. Production deployment and security verification.

## 11. Out of scope

- Team collaboration.
- AI automation.
- Subscription management.
- Social networking.
- Complex calendar integrations.
- Microservices.
- Real-time synchronization.

## 12. Success criteria

RigIT must provide a reliable, secure and usable environment where its owner can capture, organize, retrieve and preserve personal information from desktop and mobile devices.

Product principle: Capture everything. Organize naturally. Execute intentionally. Preserve knowledge.

# AE Email POC - Adverse Event Email Handling System

A backend workflow system that handles email exchange between accounts, stores emails in MongoDB, and automatically classifies received emails as adverse events.

## Overview

This system implements a complete email workflow for adverse event tracking:

1. **Outgoing Emails** - Sent from `reports@100mslabs.com` to `ksushntvmc@gmail.com`
2. **Incoming Emails** - Received via Microsoft API integration and stored in MongoDB
3. **Classification** - Automatic parsing and classification of adverse events

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                   AE Email POC System                            │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌──────────────┐      ┌──────────────┐      ┌──────────────┐  │
│  │   Sender     │      │   Receiver   │      │ Classifier   │  │
│  │ (Email Out)  │      │  (Email In)  │      │   (ML/NLP)   │  │
│  └──────┬───────┘      └──────┬───────┘      └──────┬───────┘  │
│         │                     │                     │           │
│         ▼                     ▼                     ▼           │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │                    MongoDB Database                       │  │
│  ├──────────────┬──────────────────┬────────────────────────┤  │
│  │ sent_emails  │ received_emails  │  adverse_events        │  │
│  └──────────────┴──────────────────┴────────────────────────┘  │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
                           ▲
                           │
                ┌──────────┴──────────┐
                │ Microsoft Graph API  │
                │   (M365 Mailbox)    │
                └─────────────────────┘
```

## Features

- Send emails via Microsoft Graph API
- Receive emails through webhooks
- Store all emails in MongoDB with unique IDs
- Automatic adverse event classification
- RESTful API for querying data
- Real-time email processing
- Keyword-based classification with confidence scores

## Tech Stack

- **Backend**: Go 1.25.2
- **Web Framework**: Gin
- **Database**: MongoDB
- **Email Service**: Microsoft Graph API
- **Authentication**: Azure AD (OAuth 2.0)
- **Webhooks**: Microsoft Graph Change Notifications

## Quick Start

### 1. Install Prerequisites

- Go 1.25.2+
- MongoDB (local or Atlas)
- Microsoft 365 account with admin access

### 2. Configure Environment

Copy and update the `.env` file with your credentials:

```bash
# Azure AD credentials
CLIENT_ID=your-client-id
CLIENT_SECRET=your-client-secret
TENANT_ID=your-tenant-id

# Email configuration
MAILBOX=reports@100mslabs.com
RECEIVER_EMAIL=ksushntvmc@gmail.com

# MongoDB
MONGO_URI=mongodb://localhost:27017
MONGO_DB_NAME=ae_email_poc
```

### 3. Install Dependencies

```bash
go mod download
```

### 4. Start MongoDB

```bash
brew services start mongodb-community
```

### 5. Run the Application

```bash
go run main.go
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/` | API documentation |
| GET | `/health` | Health check |
| POST | `/api/send-email` | Send email |
| GET | `/api/sent-emails` | List all sent emails |
| GET | `/api/received-emails` | List all received emails |
| GET | `/api/adverse-events` | List all adverse events |
| POST | `/webhooks/email` | Webhook for email notifications |

## Data Flow

### Sending Email Flow

```
1. POST /api/send-email
   ↓
2. Microsoft Graph API (Send Email)
   ↓
3. Save to MongoDB (sent_emails collection)
   ↓
4. Return success response
```

### Receiving Email Flow

```
1. Email arrives at reports@100mslabs.com
   ↓
2. Microsoft Graph webhook notification
   ↓
3. Fetch email via Microsoft Graph API
   ↓
4. Save to MongoDB (received_emails collection)
   ↓
5. Classify adverse event
   ↓
6. Save to MongoDB (adverse_events collection)
```

## Database Collections

### sent_emails
Stores all outgoing emails with sender, receivers, subject, body, and timestamp.

### received_emails
Stores all incoming emails with sender, receivers, subject, body, message ID, and timestamp.

### adverse_events
Stores classified adverse events with event type, description, confidence score, and source email ID.

## Classification System

The system classifies emails into four categories:

- **Critical Adverse Event** - Life-threatening conditions
- **Severe Adverse Event** - Serious health impacts
- **Moderate Adverse Event** - Significant discomfort
- **Mild Adverse Event** - Minor side effects

Classification is based on keyword matching with confidence scoring.

## Example Usage

### Send an Email

```bash
curl -X POST http://localhost:8080/api/send-email \
  -H "Content-Type: application/json" \
  -d '{
    "subject": "Adverse Event Report",
    "body": "Patient experienced severe headache after treatment."
  }'
```

### View Adverse Events

```bash
curl http://localhost:8080/api/adverse-events
```

Response:
```json
{
  "count": 1,
  "events": [
    {
      "event_id": "AE1731234567",
      "source_email_id": "IN1731234567",
      "event_type": "Severe Adverse Event",
      "description": "Patient experienced severe headache...",
      "classification_confidence": 0.87,
      "timestamp": "2025-10-15T11:00:00Z"
    }
  ]
}
```

## Setup and Configuration

For detailed setup instructions, see [SETUP.md](./SETUP.md).

Topics covered:
- MongoDB installation and configuration
- Azure AD application setup
- Microsoft Graph API permissions
- Webhook configuration with ngrok
- Testing and troubleshooting

## Project Structure

```
ae-email-poc/
├── auth/               # Azure AD authentication
│   └── graph_auth.go
├── classification/     # Adverse event classification
│   └── classifier.go
├── config/            # Database configuration
│   └── database.go
├── database/          # Database operations
│   └── email_service.go
├── email/             # Email handling
│   ├── sender..go     # Email sending
│   └── receiver.go    # Email receiving
├── models/            # Data models
│   ├── sent_email.go
│   ├── received_email.go
│   └── adverse_event.go
├── webhook/           # Webhook handlers
│   └── handler.go
├── main.go            # Application entry point
├── .env               # Environment configuration
├── go.mod             # Go module definition
├── SETUP.md           # Setup guide
└── README.md          # This file
```

## Future Enhancements

- Replace keyword classification with ML model
- Add NLP for better text analysis
- Implement email templates
- Add attachment handling
- Create admin dashboard
- Add email threading support
- Implement retry mechanisms
- Add comprehensive logging
- Set up monitoring and alerts

## License

This is a proof-of-concept project for 100mslabs.com.

## Support

For setup help and troubleshooting, refer to [SETUP.md](./SETUP.md).

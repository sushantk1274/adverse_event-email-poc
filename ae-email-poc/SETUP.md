# AE Email POC - Complete Setup Guide

This guide will walk you through setting up the Adverse Event Email Handling system from scratch.

## Table of Contents
1. [Prerequisites](#prerequisites)
2. [MongoDB Setup](#mongodb-setup)
3. [Azure AD & Microsoft Graph Setup](#azure-ad--microsoft-graph-setup)
4. [Application Configuration](#application-configuration)
5. [Running the Application](#running-the-application)
6. [Testing the Workflow](#testing-the-workflow)
7. [API Endpoints](#api-endpoints)
8. [Webhook Setup](#webhook-setup)

---

## Prerequisites

Before starting, ensure you have:

- **Go 1.25.2+** installed
- **MongoDB** (local installation or MongoDB Atlas account)
- **Microsoft 365** account with admin access
- **Azure AD** tenant access
- **ngrok** (for webhook testing)

---

## MongoDB Setup

### Option 1: Local MongoDB Installation

#### macOS
```bash
# Install MongoDB using Homebrew
brew tap mongodb/brew
brew install mongodb-community

# Start MongoDB service
brew services start mongodb-community

# Verify MongoDB is running
mongosh
```

#### Linux
```bash
# Install MongoDB
sudo apt-get install -y mongodb-org

# Start MongoDB service
sudo systemctl start mongod
sudo systemctl enable mongod

# Verify MongoDB is running
mongosh
```

#### Windows
1. Download MongoDB from https://www.mongodb.com/try/download/community
2. Install MongoDB as a service
3. Start MongoDB service from Services panel

### Option 2: MongoDB Atlas (Cloud)

1. Go to https://www.mongodb.com/cloud/atlas
2. Create a free account
3. Create a new cluster
4. Click "Connect" → "Connect your application"
5. Copy the connection string (looks like: `mongodb+srv://user:password@cluster.mongodb.net/`)
6. Update your `.env` file with this connection string

---

## Azure AD & Microsoft Graph Setup

### Step 1: Create Azure AD Application

1. Go to [Azure Portal](https://portal.azure.com)
2. Navigate to **Azure Active Directory** → **App registrations**
3. Click **New registration**
4. Fill in:
   - **Name**: `AE Email POC`
   - **Supported account types**: Single tenant
   - **Redirect URI**: Leave blank for now
5. Click **Register**

### Step 2: Get Application Credentials

1. After registration, copy the following from the **Overview** page:
   - **Application (client) ID**
   - **Directory (tenant) ID**

2. Go to **Certificates & secrets** → **New client secret**
   - **Description**: `AE Email POC Secret`
   - **Expires**: Choose appropriate expiration
   - Click **Add**
   - **Copy the secret value immediately** (you won't see it again!)

### Step 3: Configure API Permissions

1. Go to **API permissions** → **Add a permission**
2. Select **Microsoft Graph** → **Application permissions**
3. Add the following permissions:
   - `Mail.ReadWrite` - Read and write mail in all mailboxes
   - `Mail.Send` - Send mail as any user
4. Click **Grant admin consent** (requires admin privileges)

### Step 4: Configure Mailbox

1. Ensure the mailbox `reports@100mslabs.com` exists in your Microsoft 365 tenant
2. Grant the application access to the mailbox (done via API permissions above)

---

## Application Configuration

### Step 1: Clone/Download the Repository

```bash
cd /path/to/ae-email-poc
```

### Step 2: Install Dependencies

```bash
go mod download
```

### Step 3: Configure Environment Variables

Edit the `.env` file with your credentials:

```env
# Azure AD App Credentials
CLIENT_ID=your-client-id-here
CLIENT_SECRET=your-client-secret-here
TENANT_ID=your-tenant-id-here

# Email Configuration
MAILBOX=reports@100mslabs.com
RECEIVER_EMAIL=ksushantvmc@gmail.com

# Webhook Security Token
CLIENT_STATE=secret-webhook-validation-token-xyz-12345

# Server Configuration
PORT=8080

# MongoDB Configuration
MONGO_URI=mongodb://localhost:27017
MONGO_DB_NAME=ae_email_poc
```

**Important Notes:**
- Replace `CLIENT_ID`, `CLIENT_SECRET`, and `TENANT_ID` with values from Azure AD
- Update `MAILBOX` to your Microsoft 365 sender email
- Update `RECEIVER_EMAIL` to the test recipient email
- For MongoDB Atlas, update `MONGO_URI` with your connection string

---

## Running the Application

### Step 1: Start MongoDB

Ensure MongoDB is running:

```bash
# Local MongoDB
brew services start mongodb-community

# Or check if it's running
mongosh
```

### Step 2: Start the Application

```bash
go run main.go
```

You should see output like:

```
==============================================
AE Email POC - Configuration
==============================================
FROM (Mailbox):     reports@100mslabs.com
TO (Receiver):      ksushantvmc@gmail.com
Tenant ID:          f3c16113-1579-4ebd-8993-764ad7e2666c
Port:               8080
MongoDB URI:        mongodb://localhost:27017
MongoDB Database:   ae_email_poc
==============================================
Connecting to MongoDB...
✅ Connected to MongoDB successfully
✅ Initialized collections: sent_emails, received_emails, adverse_events
Testing authentication with Microsoft Graph API...
✓ Authentication successful! Token: eyJ0eXAiOiJKV1QiLCJ...
==============================================
Sending test email to ksushantvmc@gmail.com...
✓ Test email sent successfully!
✅ Sent email saved to database: OUT1731234567
==============================================
Server URL: http://localhost:8080
✓ Server is ready! Listening on port 8080
==============================================
```

---

## Testing the Workflow

### Test 1: Send Email (Outgoing)

#### Method 1: API Request

```bash
curl -X POST http://localhost:8080/api/send-email \
  -H "Content-Type: application/json" \
  -d '{
    "subject": "Test Adverse Event Report",
    "body": "Patient experienced severe headache after using product A."
  }'
```

#### Method 2: Check Sent Emails in Database

```bash
curl http://localhost:8080/api/sent-emails
```

Response:
```json
{
  "count": 1,
  "emails": [
    {
      "id": "...",
      "unique_id": "OUT1731234567",
      "sender_email": "reports@100mslabs.com",
      "receiver_emails": ["ksushantvmc@gmail.com"],
      "subject": "Test Adverse Event Report",
      "email_body": "Patient experienced severe headache...",
      "timestamp": "2025-10-15T10:30:00Z"
    }
  ]
}
```

### Test 2: Receive Email (Incoming)

1. Reply to the test email from `ksushantvmc@gmail.com` to `reports@100mslabs.com`
2. Include keywords like "severe headache", "nausea", or "critical"
3. The webhook will automatically:
   - Save the received email to `received_emails` collection
   - Classify the adverse event
   - Save the classification to `adverse_events` collection

### Test 3: View Received Emails

```bash
curl http://localhost:8080/api/received-emails
```

### Test 4: View Adverse Events

```bash
curl http://localhost:8080/api/adverse-events
```

Response:
```json
{
  "count": 1,
  "events": [
    {
      "id": "...",
      "event_id": "AE1731234567",
      "source_email_id": "IN1731234567",
      "event_type": "Severe Adverse Event",
      "description": "Patient reported continuous headache and nausea after product usage.",
      "classification_confidence": 0.91,
      "timestamp": "2025-10-15T11:00:00Z"
    }
  ]
}
```

---

## API Endpoints

### Health Check
```
GET /health
```

Returns server status and configuration.

### Send Email
```
POST /api/send-email
Content-Type: application/json

{
  "subject": "Email subject",
  "body": "Email body content"
}
```

Sends an email and stores it in `sent_emails` collection.

### List Sent Emails
```
GET /api/sent-emails
```

Returns all sent emails (sorted by timestamp, newest first).

### List Received Emails
```
GET /api/received-emails
```

Returns all received emails (sorted by timestamp, newest first).

### List Adverse Events
```
GET /api/adverse-events
```

Returns all classified adverse events (sorted by timestamp, newest first).

### Webhook Endpoint
```
POST /webhooks/email
```

Receives notifications from Microsoft Graph when new emails arrive.

---

## Webhook Setup

To receive real-time email notifications, you need to expose your local server to the internet and create a Microsoft Graph subscription.

### Step 1: Expose Local Server with ngrok

```bash
# Install ngrok (if not already installed)
brew install ngrok

# Start ngrok tunnel
ngrok http 8080
```

You'll see output like:
```
Forwarding  https://abc123.ngrok.io -> http://localhost:8080
```

Copy the `https://` URL (e.g., `https://abc123.ngrok.io`).

### Step 2: Create Webhook Subscription

```bash
# Run the subscription helper script
go run create-subscriptions.go https://abc123.ngrok.io/webhooks/email
```

You should see:
```
✅ Subscription created successfully!
Subscription ID: xxx-xxx-xxx
Expiration: 2025-10-18T10:30:00Z
```

### Step 3: Test Webhook

1. Send an email to `reports@100mslabs.com` from `ksushantvmc@gmail.com`
2. Watch your application logs - you should see:
   ```
   📧 New email received! Message ID: AAMk...
   📧 Email received from: ksushantvmc@gmail.com, Subject: Test Reply
   ✅ Received email saved to database: IN1731234567
   🔍 Classifying email: IN1731234567
   📊 Classification Result: Type=Moderate Adverse Event, Confidence=0.85
   ✅ Adverse event saved: Moderate Adverse Event (Event ID: AE1731234567)
   🎉 Email processing complete for: IN1731234567
   ```

### Step 4: Renew Subscription (Every 3 Days)

Microsoft Graph subscriptions expire after 3 days. To renew:

```bash
go run create-subscriptions.go https://abc123.ngrok.io/webhooks/email
```

---

## Database Schema

### Collection: sent_emails
```json
{
  "_id": ObjectId,
  "unique_id": "OUT1731234567",
  "sender_email": "reports@100mslabs.com",
  "receiver_emails": ["ksushantvmc@gmail.com"],
  "subject": "Email subject",
  "email_body": "Email content",
  "timestamp": ISODate("2025-10-15T10:30:00Z")
}
```

### Collection: received_emails
```json
{
  "_id": ObjectId,
  "unique_id": "IN1731234567",
  "sender_email": "ksushantvmc@gmail.com",
  "receiver_emails": ["reports@100mslabs.com"],
  "subject": "Email subject",
  "email_body": "Email content",
  "timestamp": ISODate("2025-10-15T10:45:00Z"),
  "message_id": "AAMkAGI..."
}
```

### Collection: adverse_events
```json
{
  "_id": ObjectId,
  "event_id": "AE1731234567",
  "source_email_id": "IN1731234567",
  "event_type": "Severe Adverse Event",
  "description": "Patient reported continuous headache...",
  "classification_confidence": 0.91,
  "timestamp": ISODate("2025-10-15T11:00:00Z")
}
```

---

## Classification Rules

The system uses keyword-based classification:

### Critical Adverse Event
Keywords: death, fatal, life-threatening, hospitalization, emergency, seizure, cardiac arrest, anaphylaxis, severe bleeding

### Severe Adverse Event
Keywords: severe, serious, intense, persistent, unbearable, hospitalized, unable to function, critical condition, continuous pain, extreme, aggravated

### Moderate Adverse Event
Keywords: moderate, significant, uncomfortable, distressing, nausea, vomiting, fever, rash, swelling, dizziness, shortness of breath, chest pain

### Mild Adverse Event
Keywords: mild, slight, minor, headache, tiredness, fatigue, drowsiness, dry mouth, itching

---

## Troubleshooting

### MongoDB Connection Failed
```
✗ MongoDB connection failed: connection refused
```

**Solution:**
- Ensure MongoDB is running: `brew services start mongodb-community`
- Check MongoDB URI in `.env` file
- For MongoDB Atlas, ensure IP whitelist is configured

### Authentication Failed
```
✗ Authentication failed: unauthorized_client
```

**Solution:**
- Verify `CLIENT_ID`, `CLIENT_SECRET`, and `TENANT_ID` in `.env`
- Check Azure AD app permissions are granted
- Ensure client secret hasn't expired

### Email Sending Failed
```
✗ Failed to send email: 403 Forbidden
```

**Solution:**
- Verify `Mail.Send` permission is granted in Azure AD
- Ensure admin consent is granted
- Check mailbox exists and is accessible

### Webhook Not Receiving Emails
```
No webhook notifications received
```

**Solution:**
- Ensure ngrok is running and URL is correct
- Re-run `create-subscriptions.go` with correct ngrok URL
- Check subscription hasn't expired (3-day limit)
- Verify `CLIENT_STATE` in `.env` matches webhook validation

---

## Production Considerations

1. **Security:**
   - Store credentials in Azure Key Vault or similar
   - Use managed identities for Azure resources
   - Implement API authentication
   - Use HTTPS for all endpoints

2. **Scalability:**
   - Use MongoDB replica sets for high availability
   - Implement email processing queues
   - Add rate limiting
   - Use connection pooling

3. **Monitoring:**
   - Add structured logging
   - Implement health checks
   - Set up alerts for failures
   - Track classification accuracy

4. **Classification:**
   - Replace keyword-based classification with ML model
   - Implement NLP for better accuracy
   - Add human-in-the-loop review
   - Train on historical adverse event data

---

## Support

For issues or questions:
- Check application logs for error messages
- Verify all environment variables are set correctly
- Ensure MongoDB and Azure AD are properly configured
- Review the troubleshooting section above

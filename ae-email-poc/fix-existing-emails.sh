#!/bin/bash

# Script to fix existing received emails without case_id

echo "================================================"
echo "🔧 Fixing existing emails without case_id"
echo "================================================"
echo ""

# Check which mongo client is available
if command -v mongosh &> /dev/null; then
    MONGO_CMD="mongosh ae_email_poc --quiet"
elif command -v mongo &> /dev/null; then
    MONGO_CMD="mongo ae_email_poc --quiet"
else
    echo "❌ Neither mongosh nor mongo command found"
    exit 1
fi

echo "Finding emails without case_id..."

# Count emails without case_id
count=$($MONGO_CMD --eval 'print(db.received_emails.countDocuments({case_id: null}))')

if [ "$count" -eq "0" ]; then
    echo "✓ No emails found without case_id"
    exit 0
fi

echo "Found $count email(s) without case_id"
echo ""

# Fix each email
$MONGO_CMD --eval '
var emails = db.received_emails.find({case_id: null}).toArray();
var fixed = 0;

emails.forEach(function(email) {
    // Generate new case_id
    var year = new Date().getFullYear();
    var seq = Math.floor(Math.random() * 9999) + 1;
    var caseId = "CASE" + year + "-" + String(seq).padStart(4, "0");

    print("Updating email " + email.message_id);
    print("  Assigning case_id: " + caseId);

    // Update received_email with case_id
    db.received_emails.updateOne(
        {_id: email._id},
        {$set: {case_id: caseId}}
    );

    // Create adverse_event
    var aeId = "AE-" + Date.now();
    var category = "Unknown";

    // Simple classification based on keywords
    var content = (email.subject_raw + " " + email.email_body_raw).toLowerCase();
    if (content.indexOf("death") >= 0 || content.indexOf("fatal") >= 0 || content.indexOf("life-threatening") >= 0 || content.indexOf("hospitalization") >= 0) {
        category = "Critical";
    } else if (content.indexOf("severe") >= 0 || content.indexOf("serious") >= 0 || content.indexOf("persistent") >= 0 || content.indexOf("unbearable") >= 0) {
        category = "Severe";
    } else if (content.indexOf("moderate") >= 0 || content.indexOf("nausea") >= 0 || content.indexOf("vomiting") >= 0 || content.indexOf("dizziness") >= 0) {
        category = "Moderate";
    } else if (content.indexOf("mild") >= 0 || content.indexOf("headache") >= 0 || content.indexOf("fatigue") >= 0 || content.indexOf("tiredness") >= 0) {
        category = "Mild";
    }

    var description = email.email_body_raw;
    if (description.length > 200) {
        description = description.substring(0, 200) + "...";
    }

    // Always create new adverse_event (one per received email)
    db.adverse_events.insertOne({
        case_id: caseId,
        adverse_event_id: aeId,
        source_message_id: email.message_id,
        description: description,
        adverse_event_category: category,
        parsed_fields: {
            sender_email: email.sender_email,
            subject: email.subject_raw
        },
        timestamp: new Date()
    });
    print("  Created adverse_event: " + category);

    fixed++;
    print("");
});

print("✅ Fixed " + fixed + " email(s)");
'

echo ""
echo "================================================"
echo "Current counts:"
echo "================================================"

echo -n "received_emails: "
$MONGO_CMD --eval "print(db.received_emails.countDocuments())"

echo -n "  - with case_id: "
$MONGO_CMD --eval "print(db.received_emails.countDocuments({case_id: {\$ne: null}}))"

echo -n "  - without case_id: "
$MONGO_CMD --eval "print(db.received_emails.countDocuments({case_id: null}))"

echo ""
echo -n "adverse_events: "
$MONGO_CMD --eval "print(db.adverse_events.countDocuments())"

echo ""
echo "================================================"

#!/bin/bash

# Script to migrate sent_emails from object format to array format

echo "================================================"
echo "🔄 Migrating sent_emails to array format"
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

echo "Step 1: Checking existing sent_emails..."
echo ""

$MONGO_CMD --eval '
var count = db.sent_emails.countDocuments();
print("Found " + count + " sent email(s)");
print("");

// Show one example before migration
var example = db.sent_emails.findOne();
if (example) {
    print("Example BEFORE migration:");
    print("  case_id: " + example.case_id);
    print("  subject type: " + typeof example.subject);
    print("  subject: " + JSON.stringify(example.subject));
    print("  email_body type: " + typeof example.email_body);
    print("");
}
'

echo ""
echo "Step 2: Converting subject and email_body from objects to arrays..."
echo ""

$MONGO_CMD --eval '
var sentEmails = db.sent_emails.find().toArray();
var updated = 0;

sentEmails.forEach(function(email) {
    var subjectArray = [];
    var bodyArray = [];

    // Convert subject object to array
    if (email.subject && typeof email.subject === "object" && !Array.isArray(email.subject)) {
        if (email.subject.case_id) {
            subjectArray.push({"case_id": email.subject.case_id});
        }
        if (email.subject.patient_id) {
            subjectArray.push({"patient_id": email.subject.patient_id});
        }
        if (email.subject.drug_id) {
            subjectArray.push({"drug_id": email.subject.drug_id});
        }
        if (email.subject.drug_name) {
            subjectArray.push({"drug_name": email.subject.drug_name});
        }
        if (email.subject.adverse_event_category) {
            subjectArray.push({"adverse_event_category": email.subject.adverse_event_category});
        }
    }

    // Convert email_body object to array
    if (email.email_body && typeof email.email_body === "object" && !Array.isArray(email.email_body)) {
        if (email.email_body.reporter_name) {
            bodyArray.push({"reporter_name": email.email_body.reporter_name});
        }
        if (email.email_body.reporter_email) {
            bodyArray.push({"reporter_email": email.email_body.reporter_email});
        }
        if (email.email_body.reporter_role) {
            bodyArray.push({"reporter_role": email.email_body.reporter_role});
        }
        if (email.email_body.reporter_qualification) {
            bodyArray.push({"reporter_qualification": email.email_body.reporter_qualification});
        }
        if (email.email_body.reporter_address) {
            bodyArray.push({"reporter_address": email.email_body.reporter_address});
        }
        if (email.email_body.reporter_phone) {
            bodyArray.push({"reporter_phone": email.email_body.reporter_phone});
        }
        if (email.email_body.patient_full_name) {
            bodyArray.push({"patient_full_name": email.email_body.patient_full_name});
        }
        if (email.email_body.patient_initials) {
            bodyArray.push({"patient_initials": email.email_body.patient_initials});
        }
        if (email.email_body.patient_dob) {
            bodyArray.push({"patient_dob": email.email_body.patient_dob});
        }
        if (email.email_body.patient_gender) {
            bodyArray.push({"patient_gender": email.email_body.patient_gender});
        }
        if (email.email_body.manufacturer_may_contact) {
            bodyArray.push({"manufacturer_may_contact": email.email_body.manufacturer_may_contact});
        }
        if (email.email_body.product_name) {
            bodyArray.push({"product_name": email.email_body.product_name});
        }
        if (email.email_body.product_strength_and_form) {
            bodyArray.push({"product_strength_and_form": email.email_body.product_strength_and_form});
        }
        if (email.email_body.route_of_administration) {
            bodyArray.push({"route_of_administration": email.email_body.route_of_administration});
        }
        if (email.email_body.program_name) {
            bodyArray.push({"program_name": email.email_body.program_name});
        }
        if (email.email_body.lot_batch_number) {
            bodyArray.push({"lot_batch_number": email.email_body.lot_batch_number});
        }
        if (email.email_body.expiration_date) {
            bodyArray.push({"expiration_date": email.email_body.expiration_date});
        }
    }

    // Update the document
    if (subjectArray.length > 0 || bodyArray.length > 0) {
        db.sent_emails.updateOne(
            {_id: email._id},
            {$set: {
                subject: subjectArray,
                email_body: bodyArray
            }}
        );
        updated++;
        print("  ✓ Updated: " + email.case_id + " (" + subjectArray.length + " subject fields, " + bodyArray.length + " body fields)");
    }
});

print("");
print("✅ Updated " + updated + " sent email(s)");
'

echo ""
echo "Step 3: Verifying migration..."
echo ""

$MONGO_CMD --eval '
var example = db.sent_emails.findOne();
if (example) {
    print("Example AFTER migration:");
    print("  case_id: " + example.case_id);
    print("  subject type: " + (Array.isArray(example.subject) ? "array" : typeof example.subject));
    print("  subject: " + JSON.stringify(example.subject));
    print("  email_body type: " + (Array.isArray(example.email_body) ? "array" : typeof example.email_body));
    print("  email_body sample: " + JSON.stringify(example.email_body.slice(0, 3)));
    print("");
}
'

echo ""
echo "================================================"
echo "✅ Migration complete!"
echo "================================================"
echo ""
echo "subject and email_body are now arrays of single-key objects"
echo ""

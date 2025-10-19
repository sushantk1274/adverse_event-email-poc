#!/bin/bash

# AE Email POC - Database Viewer
# Quick script to view MongoDB data

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

echo "================================================"
echo "📊 AE Email POC - Database Viewer"
echo "================================================"
echo ""

# Check which mongo client is available
if command -v mongosh &> /dev/null; then
    MONGO_CMD="mongosh ae_email_poc --quiet"
elif command -v mongo &> /dev/null; then
    MONGO_CMD="mongo ae_email_poc --quiet"
else
    echo "❌ Neither mongosh nor mongo command found"
    echo "Please install MongoDB client tools"
    exit 1
fi

# Menu
echo "Select what to view:"
echo ""
echo "  1) All collections summary"
echo "  2) Latest sent emails (5)"
echo "  3) Latest received emails (5)"
echo "  4) Latest adverse events (5)"
echo "  5) All case IDs"
echo "  6) Case details (by case_id)"
echo "  7) Unmatched emails (case_id = null)"
echo "  8) Database indices"
echo "  9) Exit"
echo ""
echo -n "Enter choice [1-9]: "
read choice

case $choice in
    1)
        echo ""
        echo -e "${CYAN}=== Collections Summary ===${NC}"
        echo ""
        echo -n "sent_emails: "
        $MONGO_CMD --eval "db.sent_emails.countDocuments()"
        echo -n "received_emails: "
        $MONGO_CMD --eval "db.received_emails.countDocuments()"
        echo -n "adverse_events: "
        $MONGO_CMD --eval "db.adverse_events.countDocuments()"
        ;;
    2)
        echo ""
        echo -e "${CYAN}=== Latest Sent Emails ===${NC}"
        echo ""
        $MONGO_CMD --eval "db.sent_emails.find().sort({timestamp:-1}).limit(5).pretty()"
        ;;
    3)
        echo ""
        echo -e "${CYAN}=== Latest Received Emails ===${NC}"
        echo ""
        $MONGO_CMD --eval "db.received_emails.find().sort({timestamp:-1}).limit(5).pretty()"
        ;;
    4)
        echo ""
        echo -e "${CYAN}=== Latest Adverse Events ===${NC}"
        echo ""
        $MONGO_CMD --eval "db.adverse_events.find().sort({timestamp:-1}).limit(5).pretty()"
        ;;
    5)
        echo ""
        echo -e "${CYAN}=== All Case IDs ===${NC}"
        echo ""
        $MONGO_CMD --eval "db.sent_emails.distinct('case_id')"
        ;;
    6)
        echo ""
        echo -n "Enter case_id (e.g., CASE2025-0001): "
        read case_id
        echo ""
        echo -e "${CYAN}=== Case Details: $case_id ===${NC}"
        echo ""
        echo -e "${YELLOW}Sent Email:${NC}"
        $MONGO_CMD --eval "db.sent_emails.find({case_id:'$case_id'}).pretty()"
        echo ""
        echo -e "${YELLOW}Received Emails:${NC}"
        $MONGO_CMD --eval "db.received_emails.find({case_id:'$case_id'}).pretty()"
        echo ""
        echo -e "${YELLOW}Adverse Event:${NC}"
        $MONGO_CMD --eval "db.adverse_events.find({case_id:'$case_id'}).pretty()"
        ;;
    7)
        echo ""
        echo -e "${CYAN}=== Unmatched Emails (Requires Manual Triage) ===${NC}"
        echo ""
        $MONGO_CMD --eval "db.received_emails.find({case_id:null, thread_matched:false}).pretty()"
        ;;
    8)
        echo ""
        echo -e "${CYAN}=== Database Indices ===${NC}"
        echo ""
        echo -e "${YELLOW}sent_emails indices:${NC}"
        $MONGO_CMD --eval "db.sent_emails.getIndexes()"
        echo ""
        echo -e "${YELLOW}received_emails indices:${NC}"
        $MONGO_CMD --eval "db.received_emails.getIndexes()"
        echo ""
        echo -e "${YELLOW}adverse_events indices:${NC}"
        $MONGO_CMD --eval "db.adverse_events.getIndexes()"
        ;;
    9)
        echo "Exiting..."
        exit 0
        ;;
    *)
        echo "Invalid choice"
        exit 1
        ;;
esac

echo ""
echo "================================================"

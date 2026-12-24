db = db.getSiblingDB('beanq_logs');

db.createUser({
    user: "beanq",
    pwd: process.env.BEANQ_MONGO_PASSWORD,
    roles: [
        { role: "readWrite", db: "beanq_logs" },
        { role: "dbAdmin", db: "beanq_logs"}
    ]
});

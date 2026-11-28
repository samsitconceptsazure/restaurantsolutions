IF DB_ID('Restaurant') IS NULL CREATE DATABASE Restaurant;
GO
USE Restaurant;
GO
IF OBJECT_ID('Menu') IS NULL BEGIN
CREATE TABLE Menu(Id int PRIMARY KEY,Name nvarchar(100) NOT NULL,Price decimal(10,2) NOT NULL CHECK(Price>=0));
INSERT Menu VALUES(1,'Masala Dosa',90),(2,'Idli Plate',50),(3,'Veg Biryani',140),(4,'Paneer Wrap',120),(5,'Filter Coffee',35),(6,'Lime Soda',45);
CREATE TABLE Orders(Id uniqueidentifier PRIMARY KEY,TableNo int NOT NULL CHECK(TableNo BETWEEN 1 AND 12),Status varchar(20) NOT NULL CHECK(Status IN ('New','Preparing','Ready','Served')),Total decimal(12,2) NOT NULL,CreatedAt datetime2 NOT NULL DEFAULT SYSUTCDATETIME(),Payload nvarchar(max) NOT NULL);
CREATE TABLE OrderItems(OrderId uniqueidentifier REFERENCES Orders(Id),MenuId int REFERENCES Menu(Id),Quantity int NOT NULL CHECK(Quantity BETWEEN 1 AND 20),Name nvarchar(100) NOT NULL,Price decimal(10,2) NOT NULL,PRIMARY KEY(OrderId,MenuId));
CREATE INDEX IX_Orders_Created ON Orders(CreatedAt DESC);
END;
GO
CREATE OR ALTER PROCEDURE CreateOrder @Id uniqueidentifier,@TableNo int,@Items nvarchar(max) AS
BEGIN
SET NOCOUNT ON; SET XACT_ABORT ON; BEGIN TRAN;
DECLARE @old nvarchar(max),@table int;
SELECT @old=Payload,@table=TableNo FROM Orders WITH(UPDLOCK,HOLDLOCK) WHERE Id=@Id;
IF @old IS NOT NULL BEGIN IF @old<>@Items OR @table<>@TableNo THROW 50002,'Conflicting replay',1; COMMIT; RETURN; END;
DECLARE @lines TABLE(MenuId int,Quantity int);
INSERT @lines SELECT MenuId,Quantity FROM OPENJSON(@Items) WITH(MenuId int,Quantity int);
IF EXISTS(SELECT 1 FROM @lines l LEFT JOIN Menu m ON m.Id=l.MenuId WHERE m.Id IS NULL) THROW 50001,'Unknown menu',1;
INSERT Orders(Id,TableNo,Status,Total,Payload) SELECT @Id,@TableNo,'New',SUM(m.Price*l.Quantity),@Items FROM @lines l JOIN Menu m ON m.Id=l.MenuId;
INSERT OrderItems SELECT @Id,m.Id,l.Quantity,m.Name,m.Price FROM @lines l JOIN Menu m ON m.Id=l.MenuId;
COMMIT;
END;
GO
IF SUSER_ID('restaurant_app') IS NULL CREATE LOGIN restaurant_app WITH PASSWORD='$(APP_PASSWORD)', CHECK_POLICY=ON;
GO
IF USER_ID('restaurant_app') IS NULL CREATE USER restaurant_app FOR LOGIN restaurant_app;
GRANT SELECT ON Menu TO restaurant_app;
GRANT SELECT ON Orders TO restaurant_app;
GRANT SELECT ON OrderItems TO restaurant_app;
GRANT UPDATE ON OBJECT::Orders (Status) TO restaurant_app;
GRANT EXECUTE ON CreateOrder TO restaurant_app;
GO

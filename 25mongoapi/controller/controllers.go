package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/ErAyush0551/buildapi/model"
	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)
const connectionString = "mongodb+srv://ayush_db_user:Ayush44922@cluster0.hpxhqn.mongodb.net/?appName=Cluster0"
const dbName = "netflix"
const colName = "watchlist"

//most important

var collection *mongo.Collection

func init() {
	//client options
	clientOptions := options.Client().ApplyURI(connectionString)

	//connect to MongoDB
	client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("MongoDB connection success")

	collection = client.Database(dbName).Collection(colName)


	//collection instance 

	fmt.Println("Collection instance created successfully")



	//check the connection

}

//MONGODB helpers - file

//insert 1 record

func insertOneMovie(movie  model.Netflix) {
	inserted ,err := collection.InsertOne(context.Background(),movie)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Inserted one Netflix movie:", inserted.InsertedID)
}


//update 1 record

func updateOneMovie(movieId string) {
	id ,_ := primitive.ObjectIDFromHex(movieId)
    filter := bson.M{"_id": id}
   update := bson.M{"$set":bson.M{"watched":true}}

   result ,err := collection.UpdateOne(context.Background(),filter,update)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Modified Count:", result.ModifiedCount)
}

//delete 1 record

func deleteOneMovie(movieId string) {
	id ,_ := primitive.ObjectIDFromHex(movieId)
   filter := bson.M{"_id": id}
    deleteCount ,err := collection.DeleteOne(context.Background(),filter)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("Deleted Count:", deleteCount.DeletedCount)
}

//delete all records from mongodb

func deleteAllMovies() int64{
    
	deleteResult ,err := collection.DeleteMany(context.Background(),bson.D{{}},nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Deleted Count:", deleteResult.DeletedCount)
	return deleteResult.DeletedCount
}

//get all movies from mongodb

func getAllMovies() []primitive.M {
	cursor ,err := collection.Find(context.Background(),bson.D{{}})
	if err != nil {
		log.Fatal(err)
	}

	var movies []primitive.M

	for cursor.Next(context.Background()) {
		var movie bson.M
		err := cursor.Decode(&movie)
		if err != nil {
			log.Fatal(err)
		}
		movies = append(movies, movie)
	}
		defer cursor.Close(context.Background())
		return movies



}

//actual controller - file
func GetMyAllMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-www-form-urlencoded")
	allMovies := getAllMovies()
	json.NewEncoder(w).Encode(allMovies)

}


func CreateMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-www-form-urlencoded")
	w.Header().Set("Allow-Control-Allow-Methods", "POST")

	var movie model.Netflix
	_ = json.NewDecoder(r.Body).Decode(&movie)
	insertOneMovie(movie)
	json.NewEncoder(w).Encode(movie)
	
}

func MarkAsWatched(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-www-form-urlencoded")
	w.Header().Set("Allow-Control-Allow-Methods", "PUT")

	params := mux.Vars(r)
	updateOneMovie(params["id"])
	json.NewEncoder(w).Encode(params["id"])
}

func DeleteOneMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-www-form-urlencoded")
	w.Header().Set("Allow-Control-Allow-Methods", "DELETE")
	params := mux.Vars(r)
	deleteOneMovie(params["id"])
	json.NewEncoder(w).Encode(params["id"])
}	


func DeleteAllMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-www-form-urlencoded")
	w.Header().Set("Allow-Control-Allow-Methods", "DELETE")

	count := deleteAllMovies()
	json.NewEncoder(w).Encode(count)
}
